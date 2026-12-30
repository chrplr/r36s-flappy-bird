# R36S (ArkOS, 64-bit ARM) build. go-sdl3 needs no C compiler and embeds SDL,
# so this cross-compiles from any machine with Go.

PORTS := dist/ports

.PHONY: all build package install test clean

all: package

# Always run: go decides what is out of date, including in replaced modules.
build:
	mkdir -p $(PORTS)/flappybird
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o $(PORTS)/flappybird/flappybird .

# Unzip the result into the card's ports/ folder.
package: build
	install -m 755 FlappyBird.sh $(PORTS)/FlappyBird.sh
	cp LICENSE LICENSE-assets LICENSES-third-party NOTICE README.md $(PORTS)/flappybird/
	rm -f dist/flappybird-r36s.zip
	cd $(PORTS) && zip -qr ../flappybird-r36s.zip FlappyBird.sh flappybird

# make install EASYROMS=/media/you/EASYROMS
install: package
	@test -n "$(EASYROMS)" || { echo "usage: make install EASYROMS=/path/to/EASYROMS" >&2; exit 1; }
	@test -d "$(EASYROMS)/ports" || { echo "no ports folder in $(EASYROMS): is the card mounted?" >&2; exit 1; }
	mkdir -p "$(EASYROMS)/ports/flappybird"
	cp $(PORTS)/FlappyBird.sh "$(EASYROMS)/ports/"
	cp $(PORTS)/flappybird/* "$(EASYROMS)/ports/flappybird/"
	sync

test:
	SDL_VIDEO_DRIVER=offscreen SDL_RENDER_DRIVER=opengles2 SDL_AUDIO_DRIVER=dummy go test -count=1 -v .

clean:
	rm -rf dist
