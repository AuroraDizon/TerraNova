<p align="center"><img src="docs/screenshots/logo.png" width="180" alt="Terra Nova's logo: the Earth at night with the sun rising behind it, in a polished blue ring"></p>

# Terra Nova

**A solar system on your PC, where every planet opens an app, a game or a website.** Put your favorite
app in the middle as the sun, let the others travel round it, and click one to open it. If it's already
open, its window comes to the front.

Terra Nova is the Earth in the [Nox Requiem system of apps](https://nox-requiem.github.io), next to
[Sol Light](https://github.com/AuroraDizon/SolLight), the sun, and [Luna](https://github.com/AuroraDizon/Luna), its moon.

> **Public beta.** Terra Nova works, but it's new. Expect rough edges, and please
> [report what you find](#reporting-problems).

![Sol Light as the sun, with Mercury, Venus, Terra Nova, Mars, Jupitoria, Plutonia and Planet X on their orbits, Luna and Europa as moons, and Pallas in the asteroid belt](docs/screenshots/system.jpg)

## A look around

| | |
|---|---|
| ![A second solar system with a blue star and made-up games](docs/screenshots/games.jpg) | ![A choice of planets](docs/screenshots/planets.jpg) |
| **More than one sky.** Make one for work and one for games, and flip between them. | **33 planets, moons and stars,** or your own pictures, in rings of polished metal. |
| ![An hourglass with purple sand](docs/screenshots/timer.jpg) | ![Charts of the time worked](docs/screenshots/charts.jpg) |
| **A focus timer,** if you want one. It's off until you turn it on. | **Charts** of the time you worked. |

<sub>The games and projects in these pictures are made up.</sub>

## Download

Get **Terra.Nova.for.Windows.zip** from the [newest release](https://github.com/AuroraDizon/TerraNova/releases/latest).

You need 64-bit Windows 10 or 11 with Microsoft Edge (Windows comes with it) or Google Chrome.

**Windows will warn you** that the app is from an unknown publisher ("Windows protected your PC").
That's because Terra Nova isn't signed with a paid certificate, not because something is wrong. Press
**More info**, then **Run anyway**. Some antivirus programs are also wary of new programs written in
Go. All the source code is here if you'd like to check it or [build it yourself](BUILDING.md).

## Getting started

1. Unzip the download somewhere it can stay, and double-click `TerraNova.exe`.
2. The first planets are placeholders. Click one to choose the app or website it opens, or choose
   **Start with an empty sky** in the welcome note.
3. Right-click a planet to change its picture, ring, text and place. The gear in the corner lists them all
   and has **Add an app**.
4. The small logos in the bottom left corner are your solar systems. The **+** makes a new one.

**The focus timer:** click the Earth and turn on **Focus timer**. From then on a click on the Earth opens
the timer, and a right-click opens its settings. It has background sounds, projects, charts, a box for
ideas and a weekly look back (a *hansei*), and it can bring in your time from Toggl.

**The Nox Requiem apps** (Sol Light, Mercury, Luna, Europa, Pallas, Jupitoria, Plutonia, Mars, Venus and Planet X) are found by themselves when they're on
your PC, and are in the list in **Add an app**. [Pallas](https://github.com/AuroraDizon/Pallas) travels in an
asteroid belt of its own.

**Updates:** Terra Nova checks this project's releases when you open it and twice a day while it's open,
and tells you when there's a new version. One click installs it. You can turn the check off in the gear.

## Privacy

No accounts, no ads, no tracking. Terra Nova asks GitHub for new versions, and asks a website you add for
its name and icon. That's all. Your planets, time and writing stay on your PC, in `%AppData%\TerraNova`.
There's more in [SECURITY.md](SECURITY.md).

## Known problems in the beta

- **Not signed on Windows**, so Windows warns on first start (see [Download](#download)).
- **Windows only** for now, and **English only**.
- **Not tried much yet:** Microsoft Store apps and big games as planets. Tell us how it goes.

## Reporting problems

- **On GitHub:** [open an issue](https://github.com/AuroraDizon/TerraNova/issues). Say which version
  (in the gear, near the bottom) and what you did just before.
- **Chat with us** on [Discord](https://discord.gg/v7X4qz9tAx).
- **Security problems:** please don't post them in public. See [SECURITY.md](SECURITY.md).

## License

MIT, by Nox Requiem. See [LICENSE](LICENSE). Some things in Terra Nova keep their own licenses, all listed in
[web/licenses.txt](web/licenses.txt): the maps on the [planets](web/img/planets/CREDITS.txt), some of the
[sounds](web/sounds/CREDITS.txt), and the fonts.
