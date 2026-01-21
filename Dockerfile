FROM golang:1.25.4-alpine AS build

WORKDIR /app

COPY . .

ENV GOCACHE=/root/.cache/go-build

RUN --mount=type=cache,target="/root/.cache/go-build" go build -o app .

FROM scratch

COPY --from=build /app ./

EXPOSE 8080

ENTRYPOINT [ "/app" ]
