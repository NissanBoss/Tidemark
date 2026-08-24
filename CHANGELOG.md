# Changelog

## v1

The first release.

Takes a snapshot of the places on your machine where a change means
something, and compares two of them, so that "I ran an installer and I do
not know what it did" has an answer.

- Shell profiles, `authorized_keys`, autostart entries, systemd user units,
  LaunchAgents and LaunchDaemons, the Startup folder, scheduled tasks, the
  four Windows registry keys that decide what starts with the machine, the
  PATH, the hosts file, and the folders on your PATH.
- The line that appeared is quoted back, because reading it is the point.
- Your account name and anything shaped like a secret are taken out first.
  A token keeps its issuer prefix and the variable in front of it keeps its
  name, so the report says where to go and revoke it without carrying it.
- A digest of each watched file, so a change made without changing the size
  or moving the clock is still noticed.

Nowhere that neither snapshot could read is ever reported as unchanged: both
being blind to the same place is agreement about nothing, and it prints
before any finding. Comparing snapshots from two different systems says so
rather than calling every difference a change.

It writes one file, the snapshot you asked for, and it holds digests rather
than copies. Nothing else in the program touches the disk, no socket is ever
opened, and the Windows registry is read through calls that cannot write to
it. Tests hold all three of those in place.

Builds for Windows, Linux and macOS, on Intel and ARM.
