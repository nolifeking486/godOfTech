# All Config Description

all changes made described briefly

## Kitty

- background blur using conf
- install theme : `kitty +kitten themes`

## Nvim

- Lazyvim
- Changed color scheme
- Closed auto complete drop down
- fixed clipboard not recognise
- perma disable relative line number
- for markdown files added formatter, map enter to double space
- custom key mapping -> nvimGod.md

## Fish

## Cliamp

- created local playlists

```bash
for dir in *
    if test -d "$dir" -a "$dir" != "cliamp"
        cliamp playlist create "$dir"
        if count "$dir"/* >/dev/null
            cliamp playlist add "$dir" "$dir"/*
        end
    end
end
```

- add custom plugin to save track with album art using yt-dlp on keypress `alt g`.
