# Media keys for TECHO5

> **Draft.** This add-on uses `buttons.claim` (catalog level `claim1`), which is not in a TECHO5 release
> yet. It is proposed in [HuskerMinion/techo5#1064](https://github.com/HuskerMinion/techo5/issues/1064)
> and lives on the [`buttons-claim`](https://github.com/rhd944dot1/techo5/tree/buttons-claim) branch
> until it is merged. Until then it only runs on a device with a test build of that branch.

Lets you take presses of a TECHO5 device's action button away from the device, so a Home Assistant
automation can give them a job of their own: play/pause, next and previous track, or anything else.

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

The long hold always stays with the device (Bluetooth pairing). A hold is left to the add-on only while
Home Assistant is connected: without it, the hold is the way to the setup page. With the hold taken,
the setup page opens with its switch in Home Assistant. The device also keeps a press it is waiting
for itself: a ringing call, alarm or timer, a running voice request, the setup page waiting to let
someone in. The choices are kept on the device and claimed again after a restart. When the add-on
stops, the button is the device's again.

Set **Double press** and **Triple press** together with **Single press**: each tap of a double or triple
is also reported as a single press first, so with Single press left at Device default the first tap
would still start a voice request.

## Play/pause, next and previous with Home Assistant

The device reports every tap as a `press` and then, a moment later, a `double_press` or
`triple_press` too. An automation in `restart` mode waits half a second after each event, so a double
press does not pause and resume first. Replace the two entity ids with your own.

```yaml
alias: Echo action button media keys
mode: restart
triggers:
  - trigger: state
    entity_id: event.living_room_echo_action_button
    not_from: unavailable
actions:
  - variables:
      press: "{{ trigger.to_state.attributes.event_type }}"
  - choose:
      - conditions: "{{ press == 'press' }}"
        sequence:
          - delay: 0.5
          - action: media_player.media_play_pause
            target:
              entity_id: media_player.living_room
      - conditions: "{{ press == 'double_press' }}"
        sequence:
          - delay: 0.5
          - action: media_player.media_next_track
            target:
              entity_id: media_player.living_room
      - conditions: "{{ press == 'triple_press' }}"
        sequence:
          - action: media_player.media_previous_track
            target:
              entity_id: media_player.living_room
```

## Building

```
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o techo5-mediakeys-arm .
```

`go.mod` builds against the `buttons-claim` branch until it is in a TECHO5 release. Try it without a
device with TECHO5's `techo5-addon-fake`:

```
techo5-addon-fake -manifest addon.json -family dot ./techo5-mediakeys
```

then type `entity single_press "Do nothing"` and `button action press`.

## License

MIT, see [LICENSE](LICENSE).
