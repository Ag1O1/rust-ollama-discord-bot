# Discord Ollama bot

- written in rust

- this bot is still very early in development so keep that in mind, currently
  not intended for other people to use and is only for my own specific discord
  bot, eventually i will refactor the code, clean it up and will be available
  for other people to use

> [!WARNING]
> This code is really unorganized at the moment and unreliable so it's
> recommended to not use any of this as reference for the time being. I wrote
> this code a long time ago when i was less experienced.

## Usage

1. have token environment variable containing the bot's token when compiling.
   There are multiple ways to do this, the one i use is via nix If you use nix,
   create a secrets.nix file and add the token variable in it

2. easiest way to get the code to work is by using the the flake.nix file for
   the dev environment which will include all packages and configuration
   required

3. cargo run

## TODO Features

- [x] basic functionallity and settings (get to a state where i can replace this
      with a previous one i made in python)
- [x] add nix development shell (for those 0.001% of nix users who might use
      this)
- [x] save system using json
- [x] unhardcode a bunch of stuff (add customizability)
- [ ] refactor
- [x] add option to change bot settings purely via discord commands for
      convinience
- [ ] add server emoji detection
- [ ] possibly add search functionallity / function calling
