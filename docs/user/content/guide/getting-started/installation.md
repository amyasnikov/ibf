---
title: "Installation"
weight: 1
---

# Installation

Infrabuf has two external dependencies:

1. PostgreSQL 17+
2. Terraform (any version you want)

You can download `infrabuf` binary for your particular platform from the [Github releases page](https://github.com/amyasnikov/infrabuf/releases/latest)


## Start PostgreSQL

The following database credentials are examples for this local walkthrough. Use your own credentials for a shared
installation.

```sh
docker run --name ibfdb \
  -e POSTGRES_USER=infrabuf \
  -e POSTGRES_PASSWORD=ibfpasswd \
  -e POSTGRES_DB=infrabuf \
  -p 127.0.0.1:5432:5432 \
  -v ibfdb:/var/lib/postgresql/data \
  -d postgres:17
```

Set the database connection for the CLI and server:

```sh
export IBF_DBURL='postgres://infrabuf:ibfpasswd@127.0.0.1:5432/infrabuf?sslmode=disable'
```

## Initialize the database and first account

Apply migrations before creating an account:

```sh
./infrabuf migrate up
```

Create a superuser. In Bash, this prompt avoids putting the password itself in shell history:

```sh
read -r -s -p 'Admin password: ' infrabuf_admin_password
printf '\n'
./infrabuf addsuperuser \
  --username admin \
  --email admin@example.com \
  --password "$infrabuf_admin_password"
unset infrabuf_admin_password
```

The CLI accepts the password as a command argument, so it can be visible to local process inspection while the command
runs. Use this bootstrap command on a trusted machine.

A superuser can create teams and users, assign memberships, and administer infrastructure. The quick start uses this
account to prepare an owner team and a consumer team.

## Run Infrabuf

```sh
./infrabuf run --bind 127.0.0.1:8009
```

`run` applies pending migrations automatically, then starts the API server and worker. Leave it running and open
<http://127.0.0.1:8009/>. Sign in as `admin` with the password you chose.

You can check that the HTTP server responds from another terminal:

```sh
curl --fail http://127.0.0.1:8009/api/v1/health
```

The response is `{"healthy":true}`. This checks the HTTP endpoint; it does not prove that a Terraform job can run.
The [Quick start]({{< relref "quick-start.md" >}}) exercises the worker as well.

## If something fails

| Symptom | Check |
| --- | --- |
| Database connection fails | Check container readiness, host port, database credentials, and `IBF_DBURL`. |
| The browser cannot connect | Check the server terminal and the address passed to `--bind`. |
| A provider or diff job fails | Check job logs, the configured Terraform path, and access to the provider registry. |

Continue with the [Quick start]({{< relref "quick-start.md" >}}).
