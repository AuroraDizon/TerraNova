# Building Terra Nova

Needs Go 1.27.5 or newer. The pages in `web/` are built into the program.

- `main.go` starting up, one copy at a time; `web.go` the window's side (a web server only this PC can reach, with a one-time ticket)
- `planets.go` the solar systems (one is shown at a time) and their planets: their order, what each opens, names and pictures, in `planets.json` and the `pictures` folder; `programs_windows.go` any program on the PC: the Start menu, shortcuts, icons, open windows
- `sites.go` planets that open a website: only http and https addresses, handed to the default browser; the site is asked once for its name and icon
- `pack.go` ready-made planets: a folder "Planets to add" beside the program (planets.json and pngs), added once; a planet can wait for an app by name and open a page until that app is found
- `apps.go` our own ten apps and finding them; what's found is kept in `%AppData%\TerraNova\terranova.json`
- `update.go` looking for a new version on GitHub, checking its signature and putting it in place; `tools/signrelease` signs one (the private key is never in this folder)
- `timer.go` the timer, which goes on when windows are closed; `timelog.go` the time worked; `toggl.go` reading Toggl's files (Detailed and Summary CSV, JSON)
- `focus.go` what the timer's windows ask for, and where windows are; `song.go` the song and sounds; `writing.go` ideas and hansei; `files.go` saving, with a copy a day in `backup`; `chime.go` the bell
- `pins_windows.go` keeps the taskbar button, and other shortcuts to Terra Nova, on the newest copy and its logo
- `win_windows.go` everything asked of Windows; `win_other.go` stand-ins so it also builds elsewhere for testing
- `web/` the windows: `index.html` (main), `timer.html`, `charts.html`, `ideas.html`, `hansei.html`. They share one line to the program (`live.js`), and one of them plays the sounds (`song.js`). `hourglass.js` draws the sand between the two pictures that `tools/hourglass.py` makes (Blender's `bpy`); `tools/sounds.py` makes `web/sounds/` (see its CREDITS.txt). `app.js`, `sky.js` (the stars) and the planets, copied from the website

`app.js` works out the orbits: it tries many arrangements and takes the one where no planet or name touches another during a turn. `tools/ring.py` (Blender's `bpy`) and `tools/rings.py` make the metal rings and the plain sun. The asteroid belt lies along the orbit of Pallas: `belt.js` draws it, and `tools/rocks.py` makes its rocks and the picture of Pallas from Pallas's own source. `tools/pluto.py` makes the picture of Plutonia, with its heart, from Plutonia's own. `tools/planets.py` draws the sets of planets in `web/img/planets/` (see its CREDITS.txt); `tools/licenses.sh` gathers all licenses in `web/licenses.txt`, which "Credits" shows. The logo's Earth is drawn from Natural Earth's maps (public domain).

Someone who had a version before 1.5.0 and never changed a planet keeps the planets it had then: Sol Light, Mercury, Luna and Planet X. Europa, new in 1.8.0, joins our other apps once when it is on the PC (`joins` in `planets.go`). So does Pallas, new in 1.10.0, behind the Earth; a planet that already opened Pallas.exe becomes it. Jupitoria, new in 1.11.0, takes the ring of Europa, which then goes round it as its moon. Plutonia, new in 1.12.0, goes just inside Planet X's ring. Mars, new in 1.13.0, goes just outside the Earth, inside the asteroid belt. Venus, new in 1.14.0, goes just inside the Earth's ring.

The page never says what to run: only what Windows' file chooser gave, an entry of the list the program made, or a web address that `siteOf` checked can be opened.

One of our own apps is recognised by its file name and the product name inside the program (or, for the first Luna, which has none, by its page title). The newest copy wins, unless one was chosen by hand.
An app whose window is already open is brought forward instead of being started again.

The window is Microsoft Edge (or Chrome) in app mode, with its own profile in `%LocalAppData%\TerraNova`.

The logos in `web/img/`, `web/icon-256.png` and `terranova.ico` come from each app's own logo files.

Build:

    python3 tools/icofix.py terranova.ico                 # after changing the icon: plain bitmaps below 256 pixels
    python3 tools/winres.py terranova.ico 1.14.1            # only after changing the icon or version
    GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui" -o TerraNova.exe .

The version is also `appVersion` in `main.go`, and goes behind `icon-256.png?` in the pages in `web/`. Test with `go test .`. To try it in an ordinary browser:
`TERRANOVA_TEST=/some/folder go run . -no-window -data /tmp/t` prints an address that works once. `TERRANOVA_PROGRAMS` is a folder to list as the Start menu there, `TERRANOVA_PICK` the file the chooser gives.

## Making your own version

Terra Nova is MIT licensed, so you're welcome to fork it, change it and share your version. For one-click updates from your own releases:

1. `go run ./tools/signrelease -newkey update.key` makes a key and prints its public half. Keep `update.key` private and backed up.
2. Put your repository and the public half at the top of `update.go`.
3. For each release, run `go run ./tools/signrelease -key update.key -version 1.14.1 -out release TerraNova.exe` and add `TerraNova.exe`, `TerraNova-update.json` and `TerraNova-update.json.sig` to a release tagged `v1.14.1`. Releases marked "pre-release" aren't seen.
