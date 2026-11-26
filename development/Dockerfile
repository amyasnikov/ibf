FROM golang:1.27

ARG TARGETARCH=amd64
ARG TERRAFORM_VERSION=1.6.6
ARG OPENTOFU_VERSION=1.13.10

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates unzip wget \
    && wget -qO /tmp/terraform.zip "https://releases.hashicorp.com/terraform/${TERRAFORM_VERSION}/terraform_${TERRAFORM_VERSION}_linux_${TARGETARCH}.zip" \
    && unzip /tmp/terraform.zip -d /usr/local/bin \
    && wget -qO /tmp/tofu.zip "https://github.com/opentofu/opentofu/releases/download/v${OPENTOFU_VERSION}/tofu_${OPENTOFU_VERSION}_linux_${TARGETARCH}.zip" \
    && unzip /tmp/tofu.zip tofu -d /usr/local/bin \
    && rm /tmp/terraform.zip /tmp/tofu.zip \
    && rm -rf /var/lib/apt/lists/*

RUN go install github.com/air-verse/air@latest

WORKDIR /app

ENTRYPOINT ["air", "--tmp_dir", "/tmp/air", "--build.cmd", "go build -o /bin/ibf ./cmd", \
    "--build.entrypoint", "/bin/ibf", "--"]
