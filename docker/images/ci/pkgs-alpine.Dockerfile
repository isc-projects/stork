FROM golang:1.26.12-alpine3.25

RUN apk add --no-cache \
    ruby-rake~13 \
    ruby~4.0 \
    ruby-dev~4.0 \
    openjdk17-jre-headless~17 \
    nodejs~26.13 \
    npm~12.2 \
    python3~3.14 \
    protoc~31.1 \
    make~4.4 \
    musl-dev~1.2 \
    mandoc~1.14 \
    gcc~15.2 \
    binutils-gold~2.45
