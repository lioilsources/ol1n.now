---
tagline: Two blue panels and everything by dragging — a file manager for people who get lost in files
visuals: {n} draft screens. They are drafts, not screenshots of a finished app — Commander is still being built. The drafts are in Czech.
---
Commander is a file manager with two panels side by side. You control it by dragging
with the mouse and there is nothing else to learn: no keyboard shortcuts, no
double-click, no holding keys while clicking.

This page describes what we are building. The pictures are draft screens, not
screenshots of a finished app. The file names in them are made up, and the drafts are
in Czech.

### Test version to download

A test version is available for Windows and Linux. It plays video and sound by itself.

- **Windows:** unzip it and run `Commander.exe`. The build is not signed yet, so Windows may
  show a SmartScreen warning: choose “More info” and “Run anyway”.
- **Linux:** make the `.AppImage` file executable (`chmod +x`) and run it.

The macOS version comes once it is signed. Until then you can try the
[web demo](https://lioilsources.github.io/Commander/).

### Who it is for

For people who search their computer for where things got saved and who are afraid of
dragging something somewhere they did not mean to. For parents, grandparents and anyone
the system file browser never suited.

### You drag commands, not files

In one panel you select files. Then you take the Copy command and drop it on the other
panel. The app tells you beforehand what will happen: “Copy 12 files from the folder
Downloads here”. The files themselves are never dragged, so you cannot drop them in the
wrong place by accident.

You set up each command beforehand with a click: for example what to do when a file with
the same name is already there. Then you just drag it.

### Selecting without Ctrl and Shift

A click selects a file, another click deselects it. Dragging over rows selects a whole
run of files at once. A filter dropped on a panel selects, say, all pictures.

### No getting lost

You always start in your favourite folder and only go down from it. The back arrow takes
you back. You never end up somewhere above it that you do not know. You add a favourite
folder with a single star.

### Opening files

Drop the Open command on a file and it opens. A video plays in a small window, and you
can have as many of them as you like. Ten thousand selected photos do not open in ten
thousand windows but in one gallery, ten at a time. The windows stay next to the main
window, so they do not get lost. Documents and other files are opened by the program you
already have for them.

### Flat view instead of search

The Flat tool shows the files from all subfolders in one list. Together with a filter it
gives you “all photos from here down”, however deeply they are buried.

### The shelf

With the Shelve command you collect files from different folders into a basket. The files
do not move, the basket only remembers where they are. The basket is a window of its own
that appears only once you use it. Then you drag it into a panel and send everything with
one command.

### Sync

Brings one folder up to date with another, for example photos on an external drive. It
first shows what it will do and waits for confirmation. With the default settings it
deletes nothing and does not overwrite newer files.

### Pack and unpack

You pack the selected files into one archive, for example when you want to send them.
You unpack a downloaded archive by dropping Unpack on it. A folder named after it is
created, so the files do not spill out among the others.

### Everything can be undone

Every operation has an Undo button at the bottom. Deleting always goes to the trash.

### Shared folders on the network

A folder from another computer or a network drive behaves like any other panel.

### What is left out on purpose

Search, keyboard shortcuts, double-click, dragging files, an “up” button, a terminal. And
also ads, tracking and accounts.

### Status

In preparation. The plan, these drafts and a practice version are done: you can try the
controls in the browser on practice files (button at the top). The app will be for Windows,
macOS and Linux. If something is missing or does not make sense to you, tell me on the “How it
works” page.
