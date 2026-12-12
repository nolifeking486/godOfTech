# Cliamp Helpers

## Create all playlists

```
for dir in ~/Music/*/
      set name (basename $dir)
      test "$name" = cliamp; and continue

      set files "$dir"*
      count $files >/dev/null; or continue

      rm -f ~/.config/cliamp/playlists/$name.toml
      cliamp playlist create "$name" $files
end
```

### Updating all playlists

```
for dir in ~/Music/*/
      set name (basename $dir)
      test "$name" = cliamp; and continue

      set files "$dir"*
      count $files >/dev/null; or continue

      echo "updating $name"
      cliamp playlist add "$name" $files
      cliamp playlist dedupe "$name"
end
```
