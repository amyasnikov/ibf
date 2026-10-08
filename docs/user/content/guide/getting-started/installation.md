---
title: "Installation"
weight: 1
---

# Installation

This guide builds Infrabuf from source and runs a local instance on Linux. The resulting executable includes the web
interface. One process runs both the API server and the background worker, with PostgreSQL storing application data,
infrastructure state, and the job queue.

If you already have access to an instance, go straight to the
[Quick start]({{< relref "quick-start.md" >}}).

## Requirements

Install these tools before starting:

| Tool | Requirement |
| --- | --- |
| Git and GNU Make | Fetch the source and run the build. |
| Go | 1.27.1 or a compatible newer version, as required by `backend/go.mod`. |
| Node.js and npm | Node.js 18.18 or later within the 18.x series; npm 9 or later. |
| Docker | Run PostgreSQL 17 for this local installation. |
| Terraform | Available on the machine that runs the worker; the development image uses 1.6.6. |
| Network access | Download build dependencies and Terraform providers. |

The Node.js requirement follows the frontend's current `package.json`. Node.js, npm, Go, and Make are build tools;
the built application needs PostgreSQL and a Terraform executable at runtime.

Check your tools:

```sh
git --version
make --version
go version
node --version
npm --version
docker --version
terraform version
```

## Build the application

```sh
git clone https://github.com/amyasnikov/infrabuf.git
cd infrabuf
make build-prod
```

If you already have a checkout, run `make build-prod` from its root instead.
The build generates the API specification, builds the frontend, and embeds it in `dist/infrabuf`.
Keep this terminal in the repository root for the following commands.

## Start PostgreSQL

The following database credentials are examples for this local walkthrough. Use your own credentials for a shared
installation.

```sh
docker run --name infrabuf-db \
  -e POSTGRES_USER=infrabuf \
  -e POSTGRES_PASSWORD=infrabuf-local \
  -e POSTGRES_DB=infrabuf \
  -p 127.0.0.1:5432:5432 \
  -v infrabuf-db:/var/lib/postgresql/data \
  -d postgres:17
```

Wait until PostgreSQL accepts connections:

```sh
docker exec infrabuf-db pg_isready -U infrabuf -d infrabuf
```

Repeat the readiness check if PostgreSQL is still starting. The named volume keeps the database when the container
stops. If port 5432 is already in use, choose another host port and use it in the connection string below.

Set the database connection for the CLI and server:

```sh
export IBF_DBURL='postgres://infrabuf:infrabuf-local@127.0.0.1:5432/infrabuf?sslmode=disable'
```

## Initialize the database and first account

Apply migrations before creating an account:

```sh
./dist/infrabuf migrate up
```

Create a superuser. In Bash, this prompt avoids putting the password itself in shell history:

```sh
read -r -s -p 'Admin password: ' infrabuf_admin_password
printf '\n'
./dist/infrabuf addsuperuser \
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
./dist/infrabuf run --bind 127.0.0.1:8009
```

`run` applies pending migrations automatically, then starts the API server and worker. Leave it running and open
<http://127.0.0.1:8009/>. Sign in as `admin` with the password you chose.

You can check that the HTTP server responds from another terminal:

```sh
curl --fail http://127.0.0.1:8009/api/v1/health
```

The response is `{"healthy":true}`. This checks the HTTP endpoint; it does not prove that a Terraform job can run.
The [Quick start]({{< relref "quick-start.md" >}}) exercises the worker as well.

## Locate Terraform

In a second terminal on the worker machine, run:

```sh
command -v terraform
```

Keep the returned absolute path, such as `/usr/local/bin/terraform`. You will enter it when creating an infrastructure.
The UI's default path may differ from the installed location. For separate workers, the configured executable must
exist at the same path on each worker that can execute the infrastructure's jobs.

## Stop and restart

Press **Ctrl+C** in the server terminal to stop Infrabuf. To stop or restart the local database:

```sh
docker stop infrabuf-db
docker start infrabuf-db
```

To restart the application in a new terminal, set `IBF_DBURL` again and run the same `infrabuf run` command.
The database volume retains accounts, configuration, blocks, and infrastructure state.

## If something fails

| Symptom | Check |
| --- | --- |
| Frontend build fails | Confirm Node.js and npm meet the repository requirements and dependencies can be downloaded. |
| Database connection fails | Check container readiness, host port, database credentials, and `IBF_DBURL`. |
| The browser cannot connect | Check the server terminal and the address passed to `--bind`. |
| A provider or diff job fails | Check job logs, the configured Terraform path, and access to the provider registry. |

Continue with the [Quick start]({{< relref "quick-start.md" >}}).
