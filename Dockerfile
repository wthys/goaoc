FROM golang:latest AS build
WORKDIR /src
COPY src /src
RUN go mod init github.com/wthys/goaoc && go mod tidy && go install
RUN go test ./... && go build -o /out/goaoc

FROM scratch AS bin
COPY --from=build /out/goaoc /
