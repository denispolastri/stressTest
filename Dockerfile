FROM golang:1.26-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /stresstest ./cmd/stresstest

FROM alpine:3.22
RUN apk --no-cache add ca-certificates && addgroup -S app && adduser -S -G app app
COPY --from=build /stresstest /usr/local/bin/stresstest
USER app
ENTRYPOINT ["/usr/local/bin/stresstest"]
