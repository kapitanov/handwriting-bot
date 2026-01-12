FROM golang:1.25-bookworm AS builder
WORKDIR /app
RUN apt-get update && apt-get install -y libsdl2-dev libsdl2-ttf-dev pkg-config
COPY . .
RUN make compile

FROM debian:bookworm
WORKDIR /
RUN apt-get update && apt-get install -y libsdl2-dev libsdl2-ttf-dev pkg-config
WORKDIR /opt/handwriting-bot
COPY --from=builder /app/.artifacts/bin/handwriting-bot /opt/handwriting-bot/handwriting-bot
CMD [ "/opt/handwriting-bot/handwriting-bot", "run" ]
