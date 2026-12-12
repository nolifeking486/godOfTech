# Video Editing

basic commands

## Split Video

```
ffmpeg -i sourceVideo.mp4 -t hh:mm:ss -c copy part1.mp4 && ffmpeg -ss hh:mm:ss -i sourceVideo.mp4 -c copy part2.mp4
```

## Concat Videos

first check that following properties are same:

- Video: codec_name, width, height, r_frame_rate, pix_fmt
- Audio: codec_name, sample_rate, channels

```
for f in video1.mp4 video2.mp4
    echo "== $f"
    ffprobe -v error -show_entries stream=codec_type,codec_name,width,height,r_frame_rate,pix_fmt,sample_rate,channels -of compact $f
end
```

if same:

```
ffmpeg -f concat -safe 0 -i (printf "file '%s'\n" (realpath video1.mp4 video2.mp4) | psub) -c copy merged.mp4
```

else:

```
ffmpeg -i video1.mp4 -i video2.mp4 -filter_complex \
"[0:v]scale=1920:1080:force_original_aspect_ratio=decrease,pad=1920:1080:(ow-iw)/2:(oh-ih)/2,setsar=1,fps=30[v0]; \
[1:v]scale=1920:1080:force_original_aspect_ratio=decrease,pad=1920:1080:(ow-iw)/2:(oh-ih)/2,setsar=1,fps=30[v1]; \
[0:a]aresample=48000[a0]; [1:a]aresample=48000[a1]; \
[v0][a0][v1][a1]concat=n=2:v=1:a=1[v][a]" \
-map "[v]" -map "[a]" -c:v libx264 -crf 20 -preset medium -c:a aac merged.mp4
```
