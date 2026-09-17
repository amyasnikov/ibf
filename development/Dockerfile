FROM golang:1.27

ARG TARGETARCH=amd64
ARG TERRAFORM_VERSION=1.6.6

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates unzip wget \
    && wget -qO /tmp/terraform.zip "https://releases.hashicorp.com/terraform/${TERRAFORM_VERSION}/terraform_${TERRAFORM_VERSION}_linux_${TARGETARCH}.zip" \
    && unzip /tmp/terraform.zip -d /usr/local/bin \
    && rm /tmp/terraform.zip \
    && rm -rf /var/lib/apt/lists/*

RUN go install github.com/air-verse/air@latest

WORKDIR /app

ENTRYPOINT ["air", "--tmp_dir", "/tmp/air", "--build.cmd", "go build -o /bin/iacinator ./cmd", \
    "--build.entrypoint", "/bin/iacinator", "--"]
