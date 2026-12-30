#!/bin/bash
# Launcher for the R36S "Ports" menu: goes in ports/, next to the flappybird folder.

cd "$(dirname "$0")/flappybird" || exit 1

export SDL_VIDEO_DRIVER=kmsdrm
export SDL_KMSDRM_DEVICE_INDEX=0
export SDL_RENDER_DRIVER=opengles2
export SDL_OPENGL_ES_DRIVER=1
export SDL_VIDEO_FORCE_EGL=1
export SDL_AUDIO_DRIVER=alsa
# Have SDL log each step of the display setup.
export SDL_LOGGING=video=debug

./flappybird -r36s > log.txt 2>&1
