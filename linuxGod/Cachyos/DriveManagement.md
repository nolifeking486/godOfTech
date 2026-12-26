# Drive Management

things learnt post death of internal hdd

## unsorted info

- windows file systems NTFS and exFat have different naming rules. ex: abc.txt = ABC.txt

```bash
find /mnt/Molecules -name '*[:*?"<>|]*'
find /mnt/Molecules | awk '{k=tolower($0); if (k in s) print "COLLISION:", $0, "<->", s[k]; else s[k]=$0}'
```

## todo

## Data Recovery HDD

## SSD Setup

## All Drive Monitoring

- Internal: `sudo smartctl -a /dev/{drive}`
- External: `sudo smartctl -a /run/media/user/drive`
- GUI: SMART Status in Info Center

## Backups

Step 1: Check Elements and Molecules are mounted either using `findmnt` or simply Dolphin with data check

Step 2: check improper names

```
find /mnt/Molecules -path /mnt/Molecules/lost+found -prune -o -name '*[:*?"<>|]*' -print
find /mnt/Molecules -path /mnt/Molecules/lost+found -prune -o -print | awk '{k=tolower($0); if (k in s) print "COLLISION:", $0, "<->", s[k]; else s[k]=$0}'
```

additionally for uneven casing:

```
find /mnt/Molecules -path /mnt/Molecules/lost+found -prune -o -name '*[[:upper:]]*' -print
```

Step 3: Dry Run

```
rsync -rtn --exclude='/lost+found' --itemize-changes /mnt/Molecules/ /run/media/devansh/Elements/molecules_backup/
```

Step 4: Real Run

```
systemd-inhibit --what=sleep:idle --who=backup --why="backup running" rsync -rt --exclude='/lost+found' --progress /mnt/Molecules/ /run/media/devansh/Elements/molecules_backup/
```

Step 5: Verify checksums

keep the old list and use it to catch silent corruption in files you haven't changed, FAILED means modified file or corrupted/problematic

```
cp ~/molecules.sha256 ~/molecules.sha256.old
cd /mnt/Molecules; and sha256sum -c --quiet --ignore-missing ~/molecules.sha256.old
```

new list written to a temporary name and moved into place if hashing succeeds

```
cd /mnt/Molecules; and find . -path ./lost+found -prune -o -type f -print0 | sort -z | xargs -0 sha256sum > ~/molecules.sha256.new; and mv ~/molecules.sha256.new ~/molecules.sha256
```

check elements against new hash

```
cd /run/media/devansh/Elements/molecules_backup; and sha256sum -c --quiet ~/molecules.sha256
cd ~
```

after this either delete '.old' or keep it as a dated copy yyyy-mm-dd format

### Do Periodically

Step 6: Mirror Molecules on Elements DRY RUN

```
rsync -rtn --delete --exclude='/lost+found' --itemize-changes /mnt/Molecules/ /run/media/devansh/Elements/molecules_backup/
```

Step 7: Mirror Molecules on Elements REAL

```
systemd-inhibit --what=sleep:idle --who=backup --why="backup running" rsync -rt --delete --exclude='/lost+found' --progress /mnt/Molecules/ /run/media/devansh/Elements/molecules_backup/
```

Repeat Step 5.
