# Burnin' Rubber+ - widescreen native port

Data East's 1982 Burnin' Rubber (the original of Bump 'n' Jump) as a native Go + Ebitengine program, re-laid-out
for 16:9 with side-panel statistics, achievements, saved high scores and the PCB's DIP switches on screen.

![Burnin' Rubber+ in widescreen, with the stats panels](docs/screenshot.png)

## How it works (honest version)

This is **not** a routine-by-routine rewrite. It is a native Go port of the whole board, following MAME's
`btime` driver (`bnj`):

- the DECO C10707 CPU module (a 6502 whose opcodes are scrambled) at 750 kHz;
- the character layer, the eight sprites kept in video RAM and the scrolling road;
- the palette RAM;
- the sound board's 6502 and its two AY-3-8910s.

The original ROMs run unmodified on top of it. The ROMs are never included and are loaded at runtime.

## Files you need

**brubber.zip** - your own copy of the MAME `brubber` set. Put it next to the program, in a `roms` folder, the
working directory or your home folder, or drag it onto the exe. Files are matched by CRC.

## Controls

| Key | Action |
| --- | --- |
| Arrows | Steer (8-way) |
| Up / Down | Speed up / slow down |
| Z / Space / Left Ctrl | Jump |
| 5 / 6 | Coin |
| 1 / 2 | Start |
| L | Widescreen / original upright |
| P | Burnin' Rubber+ panels on / off |
| Tab | DIP switches |
| F3 | Reset |
| F11 | Full screen |
| Esc | Quit |

**Gamepad:**

| Button | Action |
| --- | --- |
| D-pad / left stick | Steer |
| A or B | Jump |
| Select | Coin |
| Start | 1 player |
| X or Y | 2 players |
| Right bumper | Change view |
| Left bumper | Panels |
| Left stick click | DIP switches |
| Right stick click | Reset |
| Hold Select + Start | Quit |

## Widescreen and the Plus panels

The whole 240x256 upright picture sits in the middle of a 456x256 canvas. The read-outs the cabinet lays over the
road move into the side bars:

- **Left bar:** score, speedometer, cars in reserve and pattern.
- **Right bar:** high score.

The panels show:

- **This game:** cars crushed (and how many were worth 200, 300 and 500), 1,000 point bonuses, road points,
  deaths.
- **This car:** cars crushed and road points since the last car came on, and cars left.
- **All time:** games, best score, cars crushed, best in a game, 500 point cars, bonuses, road points, deaths.
  Saved in `stats.json`.

The counts come from the game's own code. Every award goes through one score routine, and the routine that calls it
says what happened.

## Achievements

Nine MonroeWorld achievements on the factory switches:

- crush a car, 10 cars in a game, 25 cars in a game, and a 500 point car;
- a 1,000 point bonus;
- 5,000 points without losing a car;
- 10,000, 25,000 and 50,000 points.

Progress is shared with MonroeWorld's Arcade++.

## High scores

The high score table is saved when it changes and put back at start up, using the regions MAME's hiscore.dat lists
for `brubber`.

## Building

```
go build ./cmd/brubber
```

Windows builds need no C compiler. Linux needs `libgl1-mesa-dev xorg-dev libasound2-dev`.

Development tools:

- `cmd/explore` - headless play, RAM recording, PC and write watches.
- `cmd/upshot` - widescreen PNGs.
