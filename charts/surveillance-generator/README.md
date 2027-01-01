# Surveillance Generator Helm chart

This chart runs the generator as a Kubernetes `Deployment`. The application
sends UDP packets to a configured destination and does not listen for inbound
traffic, so the chart does not create a `Service`.

Set the destination hostname and port when installing:

```sh
helm install surveillance-generator ./charts/surveillance-generator \
  --set udpServer.hostname=udp-receiver \
  --set udpServer.port=5000
```

The default image is `ghcr.io/mariusdamm/udp-generator:latest`. Override
`image.repository` and `image.tag` if your image is published elsewhere.
`sendIntervalMs` controls how often observations are sent.
