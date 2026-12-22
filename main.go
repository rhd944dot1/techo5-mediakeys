// techo5-mediakeys gives a TECHO5 device's action button other meanings, chosen in Home Assistant:
// each gesture has a select on the device's page (Device default, Do nothing). Do nothing claims the
// gesture (buttons.claim), so the device leaves it alone; Home Assistant still gets the button event, so
// an automation there gives the press its job (play/pause on a music player, say).
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The choices each select offers, as Home Assistant shows them.
const (
	ChoiceDefault = "Device default"
	ChoiceNothing = "Do nothing"
)

// Choices is every option of a gesture's select, in the order Home Assistant lists them.
var Choices = []string{ChoiceDefault, ChoiceNothing}

// gesture is one press of the action button this add-on offers a select for.
type gesture struct {
	entity string // the select's id in addon.json
	press  string // the press as the button event names it
}

// gestures are the presses offered. The device keeps a hold while Home Assistant is not connected (it
// is the way to the setup page then). The long hold, Bluetooth pairing, goes wherever its hold went, so
// it has no select of its own.
var gestures = []gesture{
	{entity: "single_press", press: addonapi.PressPress},
	{entity: "double_press", press: addonapi.PressDouble},
	{entity: "triple_press", press: addonapi.PressTriple},
	{entity: "hold", press: addonapi.PressHold},
}

// keys is the add-on's state: the choice for each gesture, by its entity id, kept in a file so it
// outlives a restart (the device does not keep an entity's state).
type keys struct {
	mu      sync.Mutex
	path    string
	choices map[string]string
}

func load(path string) *keys {
	k := &keys{path: path, choices: map[string]string{}}
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &k.choices)
	}
	for _, g := range gestures {
		if !slices.Contains(Choices, k.choices[g.entity]) {
			k.choices[g.entity] = ChoiceDefault
		}
	}
	return k
}

// set records a choice, and writes the file only when it changed.
func (k *keys) set(entity, choice string) (changed bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.choices[entity] == choice {
		return false
	}
	k.choices[entity] = choice
	if k.path != "" {
		b, _ := json.Marshal(k.choices)
		tmp := k.path + ".new"
		if err := os.WriteFile(tmp, b, 0o600); err == nil {
			_ = os.Rename(tmp, k.path)
		} else {
			log.Printf("keeping the choices failed: %v", err)
		}
	}
	return true
}

func (k *keys) choice(entity string) string {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.choices[entity]
}

// claims is what the choices claim: every gesture not left to the device. A double or triple press starts
// with a single one, and the device lets either be claimed only together with it: with Single press left
// to the device they stay the device's too, whatever their selects say.
func (k *keys) claims() []addonapi.ButtonGesture {
	k.mu.Lock()
	defer k.mu.Unlock()
	var out []addonapi.ButtonGesture
	for _, g := range gestures {
		if (g.press == addonapi.PressDouble || g.press == addonapi.PressTriple) && k.choices["single_press"] == ChoiceDefault {
			continue
		}
		if k.choices[g.entity] != ChoiceDefault {
			out = append(out, addonapi.ButtonGesture{Button: addonapi.ButtonAction, Press: g.press})
		}
	}
	return out
}

func main() {
	log.SetFlags(0)
	state := os.Getenv("TECHO5_ADDON_STATE")
	path := ""
	if state != "" {
		path = filepath.Join(state, "choices.json")
	}
	k := load(path)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	wait := time.Second
	for ctx.Err() == nil {
		err := serve(ctx, k)
		if ctx.Err() != nil {
			return
		}
		log.Printf("connection ended: %v; again in %s", err, wait)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = min(wait*2, time.Minute)
	}
}

// serve runs one connection to the device until it ends.
func serve(ctx context.Context, k *keys) error {
	c, err := addonapi.Dial(ctx, "")
	if err != nil {
		return err
	}
	defer c.Close()
	call := func(f func(context.Context) error) error {
		cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		return f(cctx)
	}
	claim := func() {
		want := k.claims()
		if err := call(func(cctx context.Context) error { _, err := c.ClaimButtons(cctx, want...); return err }); err != nil {
			log.Printf("claiming %v failed: %v", want, err)
		} else {
			log.Printf("claimed %v", want)
		}
	}
	for _, g := range gestures {
		if err := call(func(cctx context.Context) error { return c.SetEntity(cctx, g.entity, k.choice(g.entity)) }); err != nil {
			log.Printf("showing %s failed: %v", g.entity, err)
		}
	}
	claim()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-c.Done():
			return cmpErr(c.Err())
		case ev, ok := <-c.Events():
			if !ok {
				return cmpErr(c.Err())
			}
			switch ev.Event {
			case addonapi.EventEntityCommand:
				var cmd addonapi.EntityCommand
				if ev.Decode(&cmd) != nil {
					continue
				}
				choice, _ := cmd.State.(string)
				if !slices.Contains(Choices, choice) || !isGesture(cmd.ID) {
					continue
				}
				if k.set(cmd.ID, choice) {
					log.Printf("%s: %s", cmd.ID, choice)
					claim()
				}
				_ = call(func(cctx context.Context) error { return c.SetEntity(cctx, cmd.ID, choice) })
			case addonapi.EventButton:
				var b addonapi.ButtonEvent
				if ev.Decode(&b) != nil || !b.Claimed || b.Button != addonapi.ButtonAction {
					continue
				}
				// Do nothing: the press is the add-on's, and Home Assistant's event is all that is left of it.
				log.Printf("claimed %s", b.Press)
			}
		}
	}
}

func isGesture(entity string) bool {
	return slices.ContainsFunc(gestures, func(g gesture) bool { return g.entity == entity })
}

func cmpErr(err error) error {
	if err == nil {
		return errors.New("closed")
	}
	return err
}
