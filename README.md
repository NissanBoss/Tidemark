# Tidemark

What that installer actually did to your machine.

```
$ tidemark mark
  Marked 12 files and 8 other things.
  Now run whatever you wanted to watch, then run tidemark again.

$ curl -sSf https://something.dev/install.sh | sh
$ tidemark
```

```
    [RUNS   ] A service that starts on its own
               appeared: ~/.config/systemd/user/algo.service
                 + ExecStart=/opt/algo/agent

    [RUNS   ] Runs every time you open a terminal
               edited:   ~/.bashrc
                 + export PATH="$HOME/.algo/bin:$PATH"
                 + export ALGO_TOKEN=<taken out>

    [RUNS   ] Says who can log in to this machine as you
               edited:   ~/.ssh/authorized_keys
                 + ssh-rsa AAAAB3Nz deploy@ci
```

A tidemark is the line left on a wall showing how high the water came. You
take one before running something you are not sure about, and one after, and
the difference is what it left behind.

## Why not just record everything

Because everything is thousands of lines and nobody reads thousands of
lines. Run any installer and it will touch caches, logs, temporary files and
lock files by the hundred, and the one line that matters will be somewhere
in the middle of them.

So Tidemark watches a short list, and every entry on it earns its place by
answering the same question: **if something new appears here, does it get to
run, or does it get somebody in?**

| | |
|---|---|
| Shell profiles | `.bashrc`, `.zshrc`, `.profile`, fish, the PowerShell profile |
| `authorized_keys` | who can log in as you |
| Startup | autostart, systemd user units, LaunchAgents, LaunchDaemons, the Startup folder |
| Scheduled work | `cron.d`, Scheduled Tasks |
| The registry | the four `Run` keys that decide what starts with Windows |
| PATH | and which folder went to the front of it |
| `hosts` | where a name resolves to |
| `.gitconfig`, `.ssh/config` | files whose job is to name other programs to run |
| Folders on your PATH | `/usr/local/bin`, `~/.local/bin`, and the rest |

That list is the whole argument of the program. Everything else on the disk
is noise, and a tool that reported the noise would be a tool nobody reads
twice.

## It quotes the line, which is the point

The other tools I have written mask almost everything, because in those the
data was the secret. Here it is the other way round: being able to read the
line that appeared in your shell profile is the entire value, and a report
that showed it as `e****t P*********E/.a**o/b********` would help nobody.

So lines are printed as they are, and the two things that genuinely should
not be are taken out:

- **Your account name**, which is in every absolute path, becomes `<you>`.
- **Anything shaped like a secret** becomes `<taken out>`, keeping the name
  in front of it. `export THING_TOKEN=<taken out>` tells you where to go and
  revoke it without putting the token in your scrollback. Tokens with a
  known prefix keep the prefix, because that is the half that says which
  service issued it.

An ordinary line comes through untouched. There is a test for that too: a
report that mangles what it quotes is a report nobody trusts.

## A gap is not a pass

Two snapshots blind to the same place agree perfectly about it, and that
agreement means nothing at all. So anywhere neither snapshot could read is
printed first, before any finding, saying exactly that.

Comparing a snapshot from one system against one from another compares two
different lists of places, and it says so rather than calling every
difference a change.

And when nothing changed it says nothing changed **in the places worth
watching**, which is not the same as nothing having happened.

## Running it

```bash
tidemark mark
```

Then run the thing you want to watch, and:

```bash
tidemark
```

`-f` keeps the snapshot somewhere other than `before.tidemark`. `--reveal`
prints paths and lines exactly as they are, account name and all.

Exit code is 1 when something that runs, or that lets somebody in, is
different; 3 when both snapshots were blind to somewhere; 0 when nothing in
the list changed.

Windows marks anything that came from the internet, so the first run may
bring up a blue "Windows protected your PC" box. Right click the zip,
Properties, tick Unblock at the bottom, and then extract it.

## What it writes

One file: the snapshot you asked for, readable only by you on the systems
that have permissions. It holds a digest of each watched file rather than a
copy, so it is not a second copy of your ssh config lying about. The lines
of small text files are kept, because quoting the line that appeared is the
job, and that trade is made only for the small ones.

A test reads the source and fails the build if anything other than the
snapshot code learns to touch the disk.

## What it is not

It does not watch while a program runs. `strace` on Linux and Procmon on
Windows do that, and both give you every system call a program made, which
is the truth and is also forty thousand lines. This gives you the before and
the after, which is less information and more of an answer.

On Windows there are older tools in this shape: Regshot and its relatives.
They compare the whole registry, which is thorough and is why their output
is what it is. None of them run on Linux or macOS.

## Building

Needs [Go](https://go.dev) and nothing else. No dependencies at all.

```bash
go build -o tidemark .
```

```bash
go test ./...
```

The tests build a home directory of their own and point `HOME` at it, which
is also how you can try the program without touching your real one.

## Licence

MIT. Do what you like with it.
