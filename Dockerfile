FROM golang:1.25-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/dogapp .

FROM scratch

COPY --from=build --chown=65532:65532 /out/dogapp /dogapp
COPY --chown=65532:65532 dogs.json /data/dogs.json

ENV DOGS_FILE=/data/dogs.json
EXPOSE 8080
USER 65532:65532

ENTRYPOINT ["/dogapp"]
