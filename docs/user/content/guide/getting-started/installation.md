---
title: "Installation"
weight: 1
---

# Installation

InfraBuffet has two external dependencies:

1. PostgreSQL 17+
2. Terraform or OpenTofu. Install the `terraform` or `tofu` binary on the same machine as the InfraBuffet worker.

The worker requires a Terraform-compatible CLI that supports JSON version output through `version -json`. All
OpenTofu releases provide this interface. Configure the binary's absolute path when creating an infrastructure.

Download the `ibf` binary for your platform from
the [GitHub releases page](https://github.com/amyasnikov/ibf/releases/latest)


## Start PostgreSQL

The following database credentials are examples for this local walkthrough. Use your own credentials for a shared
installation.

```sh
docker run --name ibfdb \
  -e POSTGRES_USER=ibf \
  -e POSTGRES_PASSWORD=ibfpasswd \
  -e POSTGRES_DB=ibf \
  -p 127.0.0.1:5432:5432 \
  -v ibfdb:/var/lib/postgresql/data \
  -d postgres:17
```

Set the database connection for the CLI and server:

```sh
export IBF_DBURL='postgres://ibf:ibfpasswd@127.0.0.1:5432/ibf?sslmode=disable'
```

## Initialize the database and first account

`addsuperuser` command creates superuser account. `--migrate` flag applies pending DB migrations if there are any:

```sh
./ibf addsuperuser --migrate

username: admin
email: admin@example.com
password:
2026/10/10 01:28:53 INFO Superuser created successfully id=1 username=admin
```

A superuser can create teams and users, assign memberships, and administer infrastructure.

## Run InfraBuffet

```sh
./ibf run --bind 127.0.0.1:8009
```

> [!NOTE]  
> `run` starts both webserver and job worker in a single process which is convenient for a lab setup. For a production deployment it's highly recommended to start 2 separate processes with the following commands:
>
> ```sh
> ./ibf runweb --bind 127.0.0.1:8009
> ./ibf runworker
> ```


Now you can open the UI in your web browser at <http://127.0.0.1:8009> and log in with the username `admin` and the password you chose.

Continue with the [Quick start]({{< relref "quick-start.md" >}}).
