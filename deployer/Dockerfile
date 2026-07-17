FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o /out/deployer .

FROM docker:27-cli
RUN apk add --no-cache git
COPY --from=build /out/deployer /deployer
ENTRYPOINT ["/deployer"]
