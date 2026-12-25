---
tagline: Winter downhill from the rider's seat — ski, bobsleigh, skeleton and luge, steered by tilting your phone
---
Sjezd (Czech for "downhill") is a winter game seen from the rider's seat. You
race down the course and only the clock counts: **downhill skiing,
bobsleigh, skeleton and luge**. Each discipline steers differently. The skier
runs between gates, jumps and carves into the slope. The bob, skeleton and
luge fly down an ice trough and climb the banked wall in the turns.

### Controls

On a phone you steer by tilting. Tilt sideways to turn; tipping the top edge
away or towards you changes your position: tuck, aero, brake. If you'd rather not tilt, switch
to a touch stick in the settings. On a computer, arrow keys and space do it.
It plays in portrait and landscape, however you hold the phone.

The start is tapped: after the countdown you push off with the poles; in the
bob you run by tapping the left and right halves of the screen in turn, then
jump in. A good start saves tenths.

### Two modes

- **Assisted** helps with steering; a missed gate costs 1.5 s. You reach the
  finish even without steering.
- **Manual** is all yours, and a missed gate disqualifies you.

At the finish you get split times, top speed and peak G-force. Personal
records are kept in the browser for each discipline and mode.

### Physics

The ride runs on a custom deterministic simulation stepping at 1/240 s:
gravity, air drag, friction, centrifugal force in banked turns, jumps.
Automated tests hold it against an independent reference simulation in
Python, so the same run always gives the same time to the millisecond.

### Status

All four disciplines are playable, with starts, gates, results and records.
The graphics are still a grey prototype. Next come the full camera, snow,
particles and sound, then tuning how the ride feels. It plays right in the
browser; nothing to install.
