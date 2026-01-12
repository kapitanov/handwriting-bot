# Targets to run:
#  make fonts   - to download and prepare fonts
#  make compile - to compile the bot
#  make print   - to print sample images
#  make docker  - to build docker image

BOT_DOCKER_IMAGE := handwritingbot:latest

default: compile

include fonts/Makefile

compile:
	@mkdir -p .artifacts
	go build -o ./.artifacts/bin/handwriting-bot

print: compile
	./.artifacts/bin/handwriting-bot print --text "Hello world!" --output ./.artifacts/hello-en.png
	./.artifacts/bin/handwriting-bot print --text "Привет, мир!" --output ./.artifacts/hello-ru.png

run: compile
	./.artifacts/bin/handwriting-bot run

docker:
	docker buildx build -t $(BOT_DOCKER_IMAGE) --load .
