# Video Editing

basic commands

## Split Video

```
ffmpeg -i sourceVideo.mp4 -t hh:mm:ss -c copy part1.mp4 && ffmpeg -ss hh:mm:ss -i sourceVideo.mp4 -c copy part2.mp4
```
