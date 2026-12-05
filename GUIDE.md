# SnipeZilla Server Manager 2: guide

Everything the manager does, in detail. To install it, see [INSTALL.md](INSTALL.md).

- [Servers: install, watch, update, restart](#servers)
- [Crash reports](#crash-reports)
- [The web interface](#the-web-interface)
- [Backups and off-site copies](#backups-and-off-site-copies)
- [Addons](#addons-metamod-counterstrikesharp-sourcemod-amx-mod-x)
- [CS2 Workshop maps](#cs2-workshop-maps)
- [Discord and XenForo](#discord-and-xenforo)
- [Machines: one page for several machines](#machines-one-page-for-several-machines)
- [Users and rights](#users-and-rights)
- [Commands](#commands)
- [Files next to szm.exe](#files-next-to-szmexe)
- [Security](#security)

## Servers

- **Install** any server from the catalog with steamcmd: CS2, CS:S, CS 1.6, CS:CZ, TF2, L4D, L4D2, GMod, DoD/DoD:S, HL2DM, HLDM, TFC, Insurgency, NMRiH… GoldSrc (app 90) installs reliably: steamcmd is run again until the install is complete. steamcmd itself is downloaded the first time it is needed.
- **Run** each server in its own folder as its working directory. This is what CS 1.6 / hlds.exe needs to start.
- **Watch** each server two ways: its process, and a Steam query (A2S) every 30 s. If the process ends, or the server stops answering queries, it is restarted after 5 s, 15 s, then 1 min; the third restart first checks its files with steamcmd (validate). One more crash and the manager stops trying and tells you (Settings > Crash watch).
- **Update by itself:** the manager asks Steam whether each game's version is current. When an update is out, it warns the players in-game (`say`, or `sm_csay`…), stops the server, updates it and starts it again. An empty server is updated at once.
  - **Shared copy** mode: the update downloads once for all servers of a game while they keep running, and each server is stopped only for the copy. Only changed files are copied, and your `server.cfg`, `mapcycle.txt`… are never overwritten. The **Shared copies** page (Settings > steamcmd > See their files) shows each copy, the servers that update from it, and its files.
- **Metamod for CS2:** after each CS2 update the manager puts Metamod back into `gameinfo.gi` (when `addons/metamod` exists). For Left 4 Dead and L4D2, the path their `addons/metamod.vdf` needs (see [Addons](#addons-metamod-counterstrikesharp-sourcemod-amx-mod-x)).
- **Scheduled restarts:** daily at a set time, after 24 h of running, or never. With **Only when nobody plays**, it waits for the server to be empty, 6 hours at most; then the players are warned and it restarts anyway.
- **Takes servers back:** stopping or updating the manager does not stop the game servers. When it starts again it finds them running and keeps watching them.
- **Hides your Steam login tokens (GSLT)** in logs, the console and every screen.

## Crash reports

When a server crashes, or is stuck and ended, the manager keeps what was known then, and says what most likely caused it. See the server's **Crashes** tab, or the "Crash report" link on each crash in Activity.

- **The crash dump, read** (Windows): szm has Windows save a small dump of each server crash (`crashes\dumps`; the manager must run as an administrator or as its service, else the Servers page and Settings > Crash watch say so) and reads it: the exception (an access violation reading a null pointer…), the module and offset it crashed in (`server.dll+0x1A2B3C`, with its version), and the modules found on the crashed thread's stack. The addons among them (a SourceMod extension, a Metamod or CounterStrikeSharp plugin) are named: **Most likely: SourceMod extension dhooks**. A plugin crashed inside, one running when the game crashed, a module unloaded while still in use, code outside any module (a SourcePawn or .NET plugin) are told apart. **Download** gives the dump for a plugin's author (WinDbg, Visual Studio).
- **Every logs folder**: the end of the logs written during the run (the game's, SourceMod's, AMX Mod X's, CounterStrikeSharp's…), the newest first.
- **What changed in the week before the run**: plugins, configs and game files modified, and what the manager did (updates, addons pushed, files saved). A crash series often starts right after one.
- **Patterns** across the reports kept: the same crash again (by where it crashed), the plugin running in most of them, the map, while changing map, right after starting, with nobody on.
- And as before: the last lines of its console (the end of `console.log`, written as it crashed, included; "Console log" must be on), its exit code in words, Windows' record of the crash in its Application log, the text of an error window it was stuck on, and the map, players, version and use at the time. On Linux, the kernel's segfault or out-of-memory line (szm running as root). The last 30 per server are kept in `crashes/`; **Save as text** gives one to paste. Crashed servers show no Windows "has stopped working" box: they end at once, so the manager restarts them without waiting.

## The web interface

- Dashboard with live status, map, players, CPU, RAM and network of each server, the crashes of the last 24 hours, and a tile per machine (its CPU, RAM, network, disks and manager).
- Each server's Overview adds its network in and out and the size of its folder. The network is what Windows counts for the server's process, as Task Manager shows it (ETW, the Microsoft-Windows-Kernel-Network events): szm must run as administrator or as the service; otherwise the Overview shows the server's PID, and its tooltip says why. On Linux, szm reads the headers of the packets (an AF_PACKET socket, as tcpdump does) and gives each one to the server whose processes own its port: it needs root or the right CAP_NET_RAW (the systemd service of [INSTALL.md](INSTALL.md#linux) gives it; by hand: `sudo setcap cap_net_raw+ep szm`, again after each new szm). While it counts, `logman query -ets` lists the session "SnipeZilla Server Manager network".
- Live console (`-condebug`) with RCON. Source RCON uses TCP and GoldSrc RCON uses UDP.
- File manager: browse, edit configs, upload by drag-and-drop (files, or whole folders with all they hold), download, rename, delete. Columns sort both ways; tick several entries to delete them together (Activity names what went: "deleted the folder left4dead/addons/metamod"). **Copy** (or **Cut**) files and folders, then **Paste** them in another folder: of the same server, another server, an addon package or the shared copies (Ctrl+C, Ctrl+X, Ctrl+V work too). What is already there is replaced, kept as "name (2)", or skipped, as you choose; pasted in the same folder, a copy is named "name - copy". A `logs` folder shows the newest first, and **Select older than…** ticks its old files. On a wide screen, **Two panes** opens another server's files next to these (of any machine): what is ticked on one side is copied or moved straight into the folder open on the other.
- **Old logs deleted by themselves** (Settings > Logs, off by default): the files older than a number of days in every folder named `logs` of the servers (`csgo/logs`, `addons/sourcemod/logs`, `addons/counterstrikesharp/logs`…), every 6 hours.
- Map list with a drag-to-reorder map cycle editor and one-click map change. For CS2, the editor works on the server's map group in `gamemodes_server.txt` (the maps it rotates and the end-of-match vote offers), played through `+mapgroup`. A CS2 server's **Settings** pick its **Game mode** (Casual, Competitive, Wingman, Deathmatch, Arms Race, Custom: `+game_type` and `+game_mode`) and its **Map group** (None, or one of its `gamemodes_server.txt`): both are kept in its launch options, where they can still be typed.
- Per-server settings with a live command-line preview.
- Create-server wizard. Pick an empty folder and the game is installed there; pick the folder of a server you already have and it is added as it is (its program is found, its `server.cfg` RCON password kept, and it is taken over if it runs).
- Each server's **Program** (Settings tab): the one the manager found (`srcds.exe`, `srcds_win64.exe`…), or **Pick…** another one from its folder.
- Activity log.
- Users with rights and a server list per user.
- Works on a phone.

## Backups and off-site copies

On the **Backups** page (every server), a server's **Backups** tab, and Settings > Backups. A backup is a zip of each server's settings and plugins (in its game folder: `cfg`, `addons`, `*.txt`…, without logs, demos, maps or the .NET runtime of CounterStrikeSharp), by hand (the default), daily, weekly or monthly at a time, and before an update, an addons push and a restore. The newest 14 of each server are kept, in `backups/` next to szm.exe or a folder of your choice. **Restore** puts a backup's files back (the server is stopped and started again; what it has then is backed up first; files the backup does not have stay). **Files** shows what one holds; **Download** gives the zip. The Backups page lists every server's (and those of servers removed since): **Download all**, all of one server, or the ones ticked come as one zip, a folder per server; **Back up all now** backs every server up.

**Off-site copies** (Settings > Off-site copies): each new backup is also copied elsewhere, and the same number is kept there, a folder per server. To **Google Drive, OneDrive** (or Dropbox, SFTP, S3… anything [rclone](https://rclone.org) reaches): **Download rclone** (into `rclone/` of the data folder), then once, on the server (Remote Desktop), run the command shown, `rclone config --config "<data>\rclone\rclone.conf"`: `n`, a name (`gdrive`, `onedrive`), the storage (`drive`, `onedrive`), Enter for the defaults, `y` to sign in with the browser, `q`. Back in the settings, click the remote, **Test**, save. Or to **a folder**: one the Google Drive or OneDrive app syncs, another disk, a network share. Copies that fail are tried again every hour; the Backups page shows how each destination goes (**Copy now** copies what is missing).

## Addons (Metamod, CounterStrikeSharp, SourceMod, AMX Mod X)

Plugins live in **packages**: one folder per brand and version, in `addons\` next to `szm.exe` (Settings → Addons to move it):

```
addons\metamod2\addons\metamod\...                 Metamod:Source 2 (CS2)
addons\counterstrikesharp\addons\counterstrikesharp\...
addons\sourcemod\addons\sourcemod\...  cfg\sourcemod\...
addons\amxmodx\addons\amxmodx\...
```

Each package mirrors the game folder of a server (`game\csgo` for CS2, `cstrike` for CS:S and CS 1.6).

On the **Addons** page:

- **New package**, three ways to start it:
  - from the plugin's release archive;
  - from a server's `addons\<folder>`;
  - empty.
- **Upload archive** brings a new version: `.zip` or `.tar.gz`, as downloaded.
  - An archive that wraps everything in a folder is unwrapped, so `addons\` lands at the top.
  - **Replace** swaps the whole package; **Update** writes the archive's files over the package's and keeps its other files; **Add only new files** overwrites nothing.
- **Files** browses a package: upload, edit or delete single files.
- **Servers that get it**: tick the servers. A server's Settings tab has the same choice.
- **Push** copies what changed into those servers.
  - A running server stops for the copy and starts again. With players on it, you choose to warn them first or go now.
  - A server's **Update addons** button pushes all its packages.
- **What the server already has is kept**: `addons/counterstrikesharp/configs`, `addons/sourcemod/configs`, `addons/sourcemod/plugins`, `cfg/sourcemod`, `*.db`… A listed folder the server has is left exactly as it is, nothing overwritten or added, so a plugin you removed or moved to `disabled` does not come back. A listed folder the server does not have yet (a first push) is copied. To have pushes bring new plugins, take `addons/sourcemod/plugins` off the list. The list is in Settings → Addons, and wildcards work.
- Nothing is ever deleted from a server.
- **Metamod's path in `addons\metamod.vdf`** (the Source games): a push writes the package's `.vdf` over the server's (Metamod's says `addons/metamod/bin/server`), then szm checks the path in it:
  - **Left 4 Dead** and **Left 4 Dead 2** load Metamod only through their game folder: szm writes `../left4dead/addons/metamod/bin/server` (`../left4dead2/…`), at every push and before every start. Any other plugin's `addons\*.vdf` gets the same.
  - A `.vdf` the server already has as it must be is kept as it is, so pushes do not write it again.
  - A server whose own `.vdf` went through its game folder (written by hand, or with Metamod's VDF generator, for a mod) keeps that path.
  - Another game that needs it: `"metamod_game_path": true` in its entry of `games.json`.
- **32-bit servers get no 64-bit files**: a Source server with no 64-bit program in its folder (no `srcds_win64.exe`, `srcds_linux64`, `bin\x64`…: Left 4 Dead, most mods) is not given `addons\metamod_x64.vdf`, Metamod's `bin\win64`, `bin\linux64`, or SourceMod's `bin\x64` and `extensions\x64`. Its console and Activity say how many files were left out. Those an earlier push put there stay (nothing is deleted); delete them by hand if you like.
- **Metamod plugins put back**: Metamod loads each of its plugins by a `.vdf` in `addons\metamod` (`sourcemod.vdf`, `counterstrikesharp.vdf`…). Before each start, a plugin of the server's packages whose files are on the server but whose `.vdf` is missing gets it back from its package, and Activity says so. That happens when `addons\metamod` is deleted and only the metamod package is pushed again. To turn a plugin off by hand, rename its `.vdf` (`sourcemod.vdf.disabled`) or move it into `addons\metamod\disabled`: szm leaves it so.
- **CS2 Metamod line:** after every game update, every addons push and before every start, szm puts `Game csgo/addons/metamod` back into `gameinfo.gi`, right after `Game_LowViolence`, if it is missing. A server's **Metamod** setting chooses when:
  - **When addons/metamod is there** (the default),
  - **Always**,
  - **Never**.

### New versions of the addons

Each package can be checked for new versions: **Settings** in its **Updates** line, on the Addons page.

- **Where they come out:**
  - **SourceMod**, **Metamod:Source**, **AMX Mod X**: AlliedModders' builds, the newest of a branch (SourceMod 1.12, Metamod 2.0 for CS2 or 1.12 for the Source games, AMX Mod X 1.10), for the machine's system (Windows or Linux).
  - **CounterStrikeSharp**: its GitHub releases, with the .NET runtime (or without it).
  - **A GitHub project's releases**: `owner/name`, and a pattern of its archive (`*{os}*.zip`, `{os}` being windows or linux). Pre-releases can count too.
  - **A link**: an archive always at the same address (a new one is told by the version in where it leads, its name, or its date), or a small file naming the newest archive in its folder.
  - A package named `sourcemod`, `metamod1`, `metamod2`, `counterstrikesharp` or `amxmodx` is checked by itself, daily, without being set (a `metamod` package of GoldSrc servers is not: theirs is another Metamod).
- **Checked** daily (the default), every 6 hours, every hour, or only with **Check now**. Each machine checks its own packages.
- **A new version:**
  - **Tell me** (the default): Activity, Discord and the forum say so (**Updates**); **Install** on the Addons page puts it in.
  - **Install it**: done by itself.
- **Installing** downloads the archive into the package: its files over the package's, the files a push never overwrites (Settings → Addons) kept as the package has them. Then it is pushed into the servers that get the package, one at a time, their players warned first.
- **One server first**: the new version goes to one server, watched 10 minutes. Without a crash, the others get it; after a crash, they keep the version they have (**Push** gives it to them). **All the servers at once** skips the wait.
- **The version a package has** comes from the archive's name (`sourcemod-1.12.0-git7255-windows.zip`). Filled from a server, or from an archive whose name does not say it, the newest version is downloaded and its program files (`.dll`, `.so`, `.smx`, `.amxx`) compared with the package's: all the same, the package has that version. Else it stays **not known**: the next newer version is told, or **Mark as installed** says the package has the newest.
- **After crashes** (the **crash watch**, every hour by default): when a crash report blames an addon of a package (sure or likely), or a server crashes again and again after a game update, its packages are checked more often. When a newer version comes out, it is installed (even with Tell me), and the servers the manager gave up on are started again. The watch ends with the fix, after a day without those crashes, or with **Stop**. Activity, Discord and the forum say when it starts and ends (**Addons**).
- **A crash while a new version is out**: when a server crashes and a new version of one of its packages is known (Install it, or its crash watch running), the server is not restarted as it was: the new version is installed, that server first, and the push starts it (within 10 minutes; if it can not be installed, it starts at once).
- **Without its addons while it waits for a fix** (a server's Settings, off by default; CS2 and the Source games): when the manager gives up on it after such crashes, it starts it with Metamod off (out of `gameinfo.gi` for CS2, `addons\metamod.vdf` set aside for the Source games). Players can play meanwhile, without the plugins. The fix brings its addons back. If it crashes without them too, the manager stops trying, as usual, and the fix still starts it again.

## CS2 Workshop maps

On the **Maps** tab of a CS2 server: paste a map's ID or Workshop address, or a collection's (all its maps are added), and see their names, pictures and sizes (from Steam). **Play** changes to one now (`host_workshop_map`), **Start on it** makes it the map the server goes to at each start (it starts on its usual `+map`, and the manager sends `host_workshop_map` by RCON once it is up), and **collections** can be kept (one for each season, say), one of them picked with **Use** as the one played (`+host_workshop_collection`, the server downloads it and plays its maps, from its next start). Each collection shows its own maps under it (a map of two collections under both), apart from the maps added one by one. CS2 downloads the maps itself.

## Games of other engines

Besides the Source and GoldSrc games, the **New server** page has **Other engines (Unity, Unreal…)**: Rust, 7 Days to Die, ARK: Survival Evolved, Valheim, Palworld, Project Zomboid, Insurgency: Sandstorm, Squad, Unturned, Conan Exiles, V Rising, Enshrouded, Satisfactory, Killing Floor 2, DayZ, Arma 2: Operation Arrowhead, Arma 3 and Call of Duty: Black Ops III. A game whose server does not run on the machine's system (V Rising, Enshrouded, Arma 2: Operation Arrowhead and Black Ops III are Windows only) shows **not on this system**.

They are installed and updated with steamcmd like the others, watched and restarted after a crash, backed up, and their console shows when they write a console log. What differs:

- **Their command line says it all:** the server's name, port, players, join password, RCON password and map (or world) go on it, filled in from its settings. Each game's line is on the **Games** page (Edit), where it can be changed. Their other settings stay in their own files (an `.ini`, `.xml` or `.json`), listed on the server's Set up page.
- **Their ports:** a server takes its port, often the next ones, and its query and RCON ports (Rust: 28015, RCON 28016, query 28017). A next server is proposed ports that do not overlap, and a server whose ports overlap another's is refused.
- **Asked, not required to answer:** their players and map come from the Steam query when they answer it; a server that does not is not taken as frozen. Its crashes are seen all the same (its process ends).
- **Stopped cleanly:** through their RCON (Rust: quit; ARK: saveworld, then DoExit; 7 Days to Die: shutdown, through its telnet; DayZ and Arma: #shutdown, through their BattlEye RCon), or with Ctrl+C, which they take as save and quit (DayZ and Arma, whose window is not a console: their window is asked to close, as its X does). They have from 30 seconds to 3 minutes to save, as the game's Edit page says, then they are ended by force; at once when none of these could reach them. Their stop command typed in the Console (`#shutdown`, `quit`, `DoExit`…) is a stop too: it is not counted as a crash, and the server is not started again until someone starts it.
- **Players warned** before an update or a restart only when their RCON can write to them (Rust, ARK, 7 Days to Die, Palworld, Insurgency: Sandstorm, DayZ, Arma); else the server is not kept waiting.
- **Their version** is the build steamcmd installed; Steam is asked for a newer one every 30 minutes at most (steamcmd is run for it).
- **The BattlEye RCon of DayZ and Arma** is set up by the manager: as the server starts, its RCON password and port (DayZ: its port + 3, 2305; Arma: its port + 5, 2307) are written into BattlEye's config (`BEServer_x64.cfg`, `BEServer.cfg` for Arma 2), its other lines kept, with `RestrictRCon 0` so that `#shutdown` works. BattlEye takes a password of letters and numbers only, and opens its RCON (UDP) once the server has finished loading: a command sent before gets no answer, and a stop in that time is done with Ctrl+C.
- **Arma's server.cfg** is made at its first start, with its name and players: its join password, admin password and missions go there too (its Set up page). Made once, then kept as it is.
- **Not for them:** the Maps tab, server.cfg, and running without its addons while it waits for a fix (an addon package, such as Oxide for Rust, is copied in the same way). Many keep their saves outside the server's folder (Valheim, 7 Days to Die, Project Zomboid: in the user's folder): the game's notes say where, and the backups do not include them.

Each game's notes (shown when a server of it is set up) say what to know: Valheim needs a join password, DayZ needs a Steam account to download, Enshrouded takes its name and ports from its own `enshrouded_server.json`…

## Discord and XenForo

**Discord:** crashes, updates and errors are posted to channels through webhooks, with the game's icon, the server's name and hostname, in a color per kind of event. Add as many channels as wanted (Settings > Discord > Add a Discord channel), each with what it gets and for which servers: a public channel the updates and starts (the **Public** preset), a staff channel everything (**Admins**). This replaces the email alerts.

**Live status in Discord:** a channel can also show the status of its servers (its **Live status** box): one message per server, kept up to date by itself, with the game, the server's name, online or not and since when, the map, the players, the address, and the players of the last 24 hours as a chart (a bar an hour: the average, and the most on top). Nothing more than the webhook is needed: no bot to add, nothing asked of the servers. Best in a channel of its own (#server-status) where only the manager posts, with no kind of event chosen; the servers are those chosen for the channel.

- A card changes within a minute of its server (at once when it goes on or off), and at least every half hour: its "updated" time tells a manager that runs from one that stopped. Deleted in Discord by someone, it is posted again at its next change. A server or a channel taken out of the settings: its cards are deleted.
- **Join link** (optional): Discord opens web links only, not steam://. Give the address of a web page that opens Steam on the server, with `{address}` where its ip:port goes, and the cards of the Steam games get a "Join via Steam" link. The manager has such a page: `https://your-manager/join?a={address}` (the **This manager's** button), usable when players can reach the manager's address; it needs no sign-in, knows nothing, and only takes an address. Else a page of your own site.
- The address shown is the server's own when players can reach it, else the machine's address on the internet.
- What is kept (`status.json` in the data folder): the messages of the cards, and the players counted, a number a minute per server shown.

**XenForo:** the same posts on your forums through their REST API: as replies of one thread (a "Server status" thread), or each one a new thread of a forum. As many as wanted, each with what it gets and for which servers (Settings > XenForo > Add a forum); Check tests one without posting. The game icon comes with each post, as on Discord: attached (the API key needs the scope attachment:write), or shown from a folder of your site when the forum's "Game icons address" is set. The single webhook and forum of earlier versions are moved into these lists at the first start.

## Machines: one page for several machines

With servers on several machines (a Windows server in the US, an Ubuntu one in Europe…), one manager can show them all: the **hub**. The managers of the other machines, its **nodes**, link to it.

- **Each manager stays in charge of its own servers.** It watches, restarts, updates and backs them up, as before. If the link drops, or the hub is down, nothing changes for the servers.
- **The hub's page shows every server.** Each card says which machine it is on. A strip above the servers shows each machine (connected or not, servers running, RAM); click one to see only its servers.
- **Everything works the same on a node's server:** console and RCON, files (upload, download, copy), maps, settings, backups, crash reports. The hub passes the clicks to the node.
- **Copy and paste between machines:** copy (or cut) files on a server of one machine, paste them on a server of another. The hub carries them across, in the background: a bar at the bottom of the page shows how far it is (MB copied of the total). A cut removes the originals only once the copy arrived whole.
- **Settings, Addons, Games, Backups, Shared copies, New server** belong to a machine: a **Machine** bar at the top of these pages chooses which.
- **Activity** shows the events of every machine, each with its machine's name. Those of a machine whose link was down arrive when it is back.
- **The hub posts for every machine:** its Discord channels and XenForo forums get the events of all the servers, each channel with the servers it chooses (of any machine). Set them on the hub only: the other machines need none (theirs would post a second time). The live status of a channel shows the servers of every machine too; a machine that is not connected for 90 seconds has its servers shown with "No news" rather than as they were. Events that arrive more than 30 minutes late (a link that was down) go to Activity, not to the posts.
- **One sign-in:** the hub's users, with their rights. A user's server list can include servers of the nodes. On the node, what they do shows with the hub's name: "admin (US)".
- **A machine that goes offline:** its servers show "EU offline" with what they said last. After 90 seconds the hub logs an error (so Discord or XenForo hears of it if they get errors), and "connected again" when it is back.

### Linking a machine

1. On the hub: **Settings → Machines → Add a machine**. Give it a name (EU), check the hub's address (how the other machine reaches it), click **Add a machine**. A code shows: `SZM-…`. It works once, for 30 minutes.
2. On the other machine's manager: **Settings → Machines → Or link this manager to a hub**, paste the code, click **Link**.

That is all: its servers show on the hub's page within seconds. A code of another hub moves a machine to that hub at once (it leaves the one it had).

### A hub with no servers

The hub can run no game at all: on the machine of your website, for example, with every game machine linked to it as a node. Such a hub is left out of the machine strip and the Machine bars, except on **Settings** (its users, Discord, forums, machines: it opens on it) and **New server** (to give it a server after all).

### How they talk

- **The node connects to the hub, never the other way.** Nothing to open on the node's firewall, and the node's manager does not need to be on the internet at all (it can stay on `127.0.0.1:8888`).
- **Over the hub's own web address.** On the internet that must be **HTTPS** (your domain, behind IIS: see [INSTALL.md](INSTALL.md#your-domain-with-https)): the link carries RCON passwords and files. Plain `http://` is accepted only for an address on a private network (192.168.x.x, 10.x.x.x).
- **The code is used once.** The node gets its own secret in exchange, and the hub keeps only a hash of it (in `links.json`). **Remove** on the hub, or **Unlink** on the node, ends the link at once. **New code** makes a fresh one, and the old secret stops working.
- **It reconnects by itself** after a drop or a restart of either side.
- **A lost answer is not waited for.** While a node works on a request of the hub (a folder, a file, a console), it says so every 15 seconds; when the hub hears nothing of one for 45 seconds (its answer lost on a bad connection), the page is told at once instead of waiting.


Users are added on the **Users** page (top bar), each with rights and, without the right *e*, a list of the servers they see. The letters are the same as in 1.x:

| Letter | Right |
| --- | --- |
| a | Admin: everything |
| b | Manager settings |
| c | Add, install and delete servers |
| d | Users |
| e | Sees every server (without it, a user sees only the servers on their list) |
| f | Server settings and command line |
| g | Console and RCON |
| h | Update servers |
| i | Start, stop and restart |
| j | Files |

## Commands

```
szm                    run in this window (or as the service, when Windows starts it)
szm install            install and start the Windows service (as administrator)
szm uninstall          remove the service (the game servers keep running)
szm start | stop       start or stop the service
szm import <file>      import the old manager's config.xml
szm password <user>    set a user's password (if you are locked out)
szm listen <address>   save the web address: 127.0.0.1:8888 (this machine only), :8888 (every address)
szm version
```

`szm password` works at once, even while the manager runs. `szm listen` is Settings → General → **Web interface address**, for when you can not reach the page. The manager uses it at its next start: on Windows `szm stop` then `szm start` (as administrator); on Linux `sudo /opt/szm/szm listen 127.0.0.1:8888`, then `sudo systemctl restart szm`.

Options:

- `-data <folder>` keeps the data somewhere other than next to `szm.exe`.
- `-listen 127.0.0.1:8888` uses another web address for this run only, without saving it.

## Files next to szm.exe

| File | What it is |
| --- | --- |
| `szm.json` | Settings and servers. It is written by the web interface; you can edit it while the manager is stopped. |
| `users.json` | Users. Passwords are stored as PBKDF2-SHA256 hashes. |
| `state.json` | Which servers should run and the processes the manager started. |
| `addon-updates.json` | The addon packages' versions: the one each has, the newest out, the crash watches. |
| `logs\YYYY-MM-DD.log` | Activity, one file per day, kept 14 days by default. |
| `games.json` | The games added or changed: on the **Games** page (top bar), or by hand (the format of `internal/games/games.json`; an entry with the key of a built-in game replaces it; one with `"engine": "other"` gives its command line, ports, RCON and stop commands: see [Games of other engines](#games-of-other-engines)). Read again within seconds when it changes, no restart; a mistake in it is shown with its line and column on the Games page and in Activity, and the games stay as they were until it is fixed. The built-in list (`internal/games/games.json`) is part of szm.exe: build again after changing it. |
| `steamcmd\` | steamcmd, downloaded when first needed (unless you point to yours in Settings). |
| `cache\` | Shared copies of the games, for servers in shared-copy mode. |
| `szm.log` | What the service prints. |
| `setup-code.txt` | Until the admin account is created: the code to create it from another machine. |
| `backups\` | The backups, a folder per server (unless Settings > Backups says another folder). |
| `crashes\` | The crash reports, and `crashes\dumps` the crash dumps Windows saves. |
| `addons\` | The addon packages (unless Settings > Addons says another folder). |
| `icons\` | Game icons uploaded on the Games page. |
| `rclone\` | rclone and its `rclone.conf`, for off-site copies to Google Drive, OneDrive… |
| `links.json` | The machines linked to this manager (on a hub), or the hub it is linked to (on a node), with their secrets. |

`szm.json`, `users.json`, `links.json`, `rclone\rclone.conf` and the logs hold RCON passwords, tokens and access to your cloud drive: keep them private, and out of any backup you share.

## Security

- Sign-in uses a session cookie (`HttpOnly`, `SameSite=Strict`, and `Secure` over HTTPS).
- Every change must carry a header that a page from another site cannot send.
- Failed sign-ins are slowed down.
- File access is limited to each server's own folder.
- Forwarded headers are trusted only from a proxy on the same machine.
- On its own, szm speaks plain HTTP. On the internet, put it behind IIS with HTTPS (see [INSTALL.md](INSTALL.md#your-domain-with-https)), or keep it on `127.0.0.1:8888` and reach it through RDP or an SSH tunnel.
