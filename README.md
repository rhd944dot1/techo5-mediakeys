# Media keys for TECHO5

Lets you take presses of a TECHO5 device's action button away from the device, so a Home Assistant
automation can give them a job of their own: play/pause, next and previous track, or anything else.

Needs **TECHO5 Dot v1.0.114 or later** and a device with an action button: the Echo Dots (not the Echo
Pop, which has none), the Echo Input and the Echo 2nd gen. Tested on an Echo Dot 5th gen.

## Install

1. Open the device's setup page, go to the **System** tab and install **Media keys** from the
   **Add-ons** card.
2. In Home Assistant, open the device's page and set the presses you want to use to **Do nothing**.
3. Give those presses a job with [the automation or the blueprint below](#playpause-next-and-previous-with-home-assistant).

## What it does

The add-on adds four selects to the device's page in Home Assistant, under **Configuration**:

| Select | Options |
| --- | --- |
| Single press | Device default · Do nothing |
| Double press | Device default · Do nothing |
| Triple press | Device default · Do nothing |
| Hold | Device default · Do nothing |

- **Device default**: the device does what it always does: a single press starts a voice request or
  pauses what plays, a double press starts or stops the radio kept on the device and stops Music
  Assistant, a hold opens the setup page. A triple press does nothing of its own.
- **Do nothing**: the device leaves that press alone. Home Assistant still gets it as the action button
  event, so an automation decides what it does.

Holding on past the hold (five seconds, Bluetooth pairing) goes with the hold: at Device default it
pairs as ever, at Do nothing it does nothing, and pairing is started from Home Assistant or by voice. A
hold is left to the add-on only while
Home Assistant is connected: without it, the hold is the way to the setup page. With the hold taken,
the setup page opens with its switch in Home Assistant. The device also keeps a press it is waiting
for itself: a ringing call, alarm or timer, a running voice request, the setup page or Wi-Fi setup over
Bluetooth waiting to let someone in, the wake light an alarm left on. The choices are kept on the device and claimed again after a restart. When the add-on
stops, the button is the device's again.

**Double press** and **Triple press** take effect only while **Single press** is set to Do nothing too:
each tap of a double or triple is also a single press first, which would start a voice request. With
Single press at Device default the device keeps all three.

> **Turn your automation off before you set a press back to Device default, stop the add-on or remove
> it.** Home Assistant gets every press, whoever acts on it. The device then does its own thing and the
> automation acts on top: the music pauses and plays on at once, for example.
>
> The same goes for the presses the device keeps for itself (above): one that stops a ringing alarm or
> timer reaches the automation too, so with play/pause on the single press the music may start.

The add-on opens no port, sends nothing over the network and keeps only the four choices
(`choices.json`, a few bytes, written when one changes).

## Play/pause, next and previous with Home Assistant

The device reports every tap as a `press` and then, a moment later, a `double_press` or
`triple_press` too. An automation in `restart` mode waits half a second after a press, so a double
press does not pause and resume first. Replace the two entity ids with your own.

```yaml
alias: Echo action button media keys
mode: restart
triggers:
  - trigger: event.received
    target:
      entity_id: event.living_room_echo_action_button
    options:
      event_type: [press]
    id: single
  - trigger: event.received
    target:
      entity_id: event.living_room_echo_action_button
    options:
      event_type: [double_press]
    id: double
  - trigger: event.received
    target:
      entity_id: event.living_room_echo_action_button
    options:
      event_type: [triple_press]
    id: triple
actions:
  - choose:
      - conditions:
          - condition: trigger
            id: single
        sequence:
          - delay: 0.5
          - action: media_player.media_play_pause
            target:
              entity_id: media_player.living_room
      - conditions:
          - condition: trigger
            id: double
        sequence:
          - delay: 0.5
          - action: media_player.media_next_track
            target:
              entity_id: media_player.living_room
      - conditions:
          - condition: trigger
            id: triple
        sequence:
          - action: media_player.media_previous_track
            target:
              entity_id: media_player.living_room
```

### Or as a blueprint

[![Open your Home Assistant instance and show the blueprint import dialog with this blueprint pre-filled.](https://my.home-assistant.io/badges/blueprint_import.svg)](https://my.home-assistant.io/redirect/blueprint_import/?blueprint_url=https%3A%2F%2Fgithub.com%2Frhd944dot1%2Ftecho5-mediakeys%2Fblob%2Fmain%2Fblueprints%2Fmedia_keys.yaml)

[`blueprints/media_keys.yaml`](blueprints/media_keys.yaml) asks for the action button and one action
for each of single, double and triple press and hold; a press left empty does nothing. For
play/pause: add an action, **By type**, **Media**, **Play/pause**, then choose the player as its target.
Next and previous track the same way. The wait after a press is under **Settings**.

## Building

`./build.sh` builds `bin/techo5-mediakeys-arm` and `-arm64` with `addon.json` and `SHA256SUMS`, as a
release carries them. `go tool mkcatalog -manifest addon.json` checks the manifest the way a device
does. A `vX.Y.Z` tag builds the same in GitHub Actions, attests the files and publishes the release with the
notes in [`RELEASE_NOTES.md`](RELEASE_NOTES.md).

Try it without a device with TECHO5's `techo5-addon-fake`:

```
go build -o techo5-mediakeys . && techo5-addon-fake -manifest addon.json -family dot ./techo5-mediakeys
```

then type `entity single_press "Do nothing"` and `button action press`.

## License

MIT, see [LICENSE](LICENSE).
