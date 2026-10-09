---
title: "Administration and operations"
weight: 5
bookCollapseSection: true
---

# Administration and operations

These guides are for the people running the application and database, rather than consumers requesting infrastructure.

- [Deployment](deployment/): build and run the web server and worker.
- [Configuration](configuration/): CLI flags, environment variables, and stored application settings.
- [Authentication and teams](authentication/): local accounts, LDAP, sessions, and membership.
- [Scaling and workers](scaling/): job concurrency, replicas, and worker requirements.
- [Backup and recovery](backup/): preserve the database and Terraform state, and test restoration.
- [Upgrading](upgrading/): migration behavior and the limits of the current unreleased schema.
- [Troubleshooting](troubleshooting/): diagnose authentication, jobs, Terraform, and source problems.

Start with [installation](../getting-started/installation/) for a local instance, then adapt the deployment and recovery
procedures to your operating environment.
