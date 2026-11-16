FROM cruizba/ubuntu-dind:noble-29.8.2

ENV DOCKER_HOST=tcp://docker:2375

RUN apt-get update && apt-get install -y \
    openjdk-17-jre-headless=17.* \
    python3.12=3.12.* \
    python3.12-venv=3.12.* \
    rake=13.0.* \
    nodejs=18.19.* \
    npm=9.2.* \
    protobuf-c-compiler=1.4.*

CMD [ "bash" ]