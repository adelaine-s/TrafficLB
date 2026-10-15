FROM golang:1.26 AS builder

WORKDIR /src

#install dependencies
COPY go.mod go.sum ./
RUN go mod download 

#build go program
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/lb .

#final deployment image
FROM ubuntu:24.04 AS runtime

RUN apt-get update && apt-get install -y --no-install-recommends curl \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd -g 1001 lbgroup && \
    useradd -u 1001 -g lbgroup -m -d /lb -s /bin/false lbuser

COPY --from=builder --chown=lbuser:lbgroup /bin/lb /usr/local/bin/lb

USER lbuser 

ENTRYPOINT [ "/usr/local/bin/lb" ]
