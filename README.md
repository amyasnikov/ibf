# InfraBuffet (IBF)

**Make your infrastructure self-service.**

InfraBuffet is a self-hosted web app that lets a team safely share part of the infrastructure it owns. The owner
chooses who gets access and what they can change. Those teams can then make changes themselves via web forms provided
by the owner team.

[How it works](#how-it-works) · [See it in action](#see-it-in-action) · [Install InfraBuffet](#try-it-yourself)

## How it works

- **Standard workflow (no InfraBuffet)** A customer team needs infrastructure → files a Jira ticket → the ticket is
  assigned to an infrastructure engineer → the engineer provisions what the team needs.
- **InfraBuffet workflow.** An infrastructure engineer defines what a customer team can provision → grants the team
  access → the customer team handles the provisioning itself via web forms. No more Jira, no more routine tasks.

The infrastructure owner creates a form in InfraBuffet and connects it to a Terraform or OpenTofu module. The module
defines what to manage. The form exposes the settings other teams can change and checks what they enter. A cusomter
team fills in the form, reviews what will change, and applies the plan on its own.

Don't speak Terraform? Your AI agent does. Just connect it to
[InfraBuffet's MCP](https://infrabuffet.pages.dev/guide/advanced/mcp/)
and it'll provision everything for you.

## See it in action

**Scenario** - A platform team owns the company's DNS server. An app team wants to create DNS records for its services
without filing a ticket each time.

The owner gives the app team a form that accepts hostnames under `example.com` and asks for the IP addresses they
should point to.

![DNS record form filled in for checkout.example.com](docs/images/ibf_dns_form.png)

*The app team enters `checkout.example.com` and its IP addresses.*

The app team reviews the proposed change. When they apply the plan, InfraBuffet creates the record on the company's
shared DNS server.

![InfraBuffet previewing the proposed DNS change](docs/images/ibf_dns_diff.png)

*The plan shows one new DNS record pointing to the addresses entered in the form.*

## Try it yourself

Follow the [installation guide](https://infrabuffet.pages.dev/guide/getting-started/installation/) to run InfraBuffet
locally.
Then try the DNS example in the [quick start](https://infrabuffet.pages.dev/guide/getting-started/quick-start/).

## Documentation

- [Core concepts](https://infrabuffet.pages.dev/guide/getting-started/concepts/)
- [Prepare infrastructure for other teams](https://infrabuffet.pages.dev/guide/preparing-infrastructure/)
- [Provision resources and apply
  changes](https://infrabuffet.pages.dev/guide/using-infrastructure/provision-diff-apply/)
- [Troubleshooting](https://infrabuffet.pages.dev/guide/using-infrastructure/jobs/)
- [Deploy and administer InfraBuffet](https://infrabuffet.pages.dev/guide/administration/)
- [API access](https://infrabuffet.pages.dev/guide/advanced/api-access/)
- [MCP for AI agents](https://infrabuffet.pages.dev/guide/advanced/mcp/)
