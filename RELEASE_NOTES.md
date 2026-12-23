First release. Media keys frees the action button of a TECHO5 device for Home Assistant, so a press can
play and pause, skip a track, or do anything else an automation can do.

**Needs TECHO5 Dot v1.0.114 or later** and a device with an action button: the Echo Dots (not the Echo
Pop), the Echo Input and the Echo 2nd gen. Tested on an Echo Dot 5th gen.

- Four selects in Home Assistant, for single, double and triple press and hold: **Device default** or
  **Do nothing**. With Do nothing the device leaves the press alone, and Home Assistant still gets it.
- Double and triple press take effect only while single press is set to Do nothing too.
- The device keeps a press it is waiting for itself, such as one that stops an alarm or a timer.
- A blueprint gives each press an action of your own. The README also has an automation for play/pause,
  next and previous track.
- No ports, no root, nothing sent over the network.

Turn your automation off before you set a press back to Device default, stop the add-on or remove it.
Otherwise the device and the automation both act on the press.
