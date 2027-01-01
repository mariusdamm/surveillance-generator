# Surveillance Generator

This application periodically sends sample surveillance observations over UDP.
Configure the destination with `UDP_SERVER_HOSTNAME` and `UDP_SERVER_PORT`, and
the send interval in milliseconds with `SEND_INTERVALL_MS`.

## Kubernetes

A Helm chart is available in [`charts/surveillance-generator`](charts/surveillance-generator).
Install it by specifying the UDP receiver's hostname and port:

```sh
helm install surveillance-generator ./charts/surveillance-generator \
  --set udpServer.hostname=udp-receiver \
  --set udpServer.port=5000
```

The chart defaults to `ghcr.io/mariusdamm/udp-generator:latest`. Override
`image.repository` and `image.tag` if your image is published elsewhere.
`sendIntervalMs` sets how often observations are sent. The chart creates a
Deployment only; the generator sends outbound UDP traffic and does not listen
for inbound connections.
