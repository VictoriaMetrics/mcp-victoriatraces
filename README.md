# VictoriaTraces MCP Server

[![Latest Release](https://img.shields.io/github/v/release/VictoriaMetrics-Community/mcp-victoriatraces?sort=semver&label=&filter=!*-victoriatraces&logo=github&labelColor=gray&color=gray&link=https%3A%2F%2Fgithub.com%2FVictoriaMetrics-Community%2Fmcp-victoriatraces%2Freleases%2Flatest)](https://github.com/VictoriaMetrics-Community/mcp-victoriatraces/releases)
[![Trust Score](https://archestra.ai/mcp-catalog/api/badge/quality/VictoriaMetrics-Community/mcp-victoriatraces)](https://archestra.ai/mcp-catalog/victoriametrics-community__mcp-victoriatraces)
![License](https://img.shields.io/github/license/VictoriaMetrics-Community/mcp-victoriatraces?labelColor=green&label=&link=https%3A%2F%2Fgithub.com%2FVictoriaMetrics-Community%2Fmcp-victoriatraces%2Fblob%2Fmain%2FLICENSE)
![Slack](https://img.shields.io/badge/Join-4A154B?logo=slack&link=https%3A%2F%2Fslack.victoriametrics.com)
![X](https://img.shields.io/twitter/follow/VictoriaMetrics?style=flat&label=Follow&color=black&logo=x&labelColor=black&link=https%3A%2F%2Fx.com%2FVictoriaMetrics)
![Reddit](https://img.shields.io/reddit/subreddit-subscribers/VictoriaMetrics?style=flat&label=Join&labelColor=red&logoColor=white&logo=reddit&link=https%3A%2F%2Fwww.reddit.com%2Fr%2FVictoriaMetrics)

The implementation of [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server for [VictoriaTraces](https://docs.victoriametrics.com/victoriatraces/).

This provides access to your VictoriaTraces instance and seamless integration with [VictoriaTraces APIs](https://docs.victoriametrics.com/victoriatraces/querying/#http-api) and [documentation](https://docs.victoriametrics.com/victoriatraces/).
It can give you a comprehensive interface for traces, observability, and debugging tasks related to your VictoriaTraces instances, enable advanced automation and interaction capabilities for engineers and tools.

## Features

This MCP server allows you to use almost all read-only APIs of VictoriaTraces:

- Get services and operations (span names)
- Query traces, explore and analyze traces data
- Integration with [VictoriaMetrics Cloud](https://docs.victoriametrics.com/victoriametrics-cloud/) VictoriaTraces deployments
 
In addition, the MCP server contains embedded up-to-date documentation and is able to search it without online access.

More details about the exact available tools and prompts can be found in the [Usage](#usage) section.

You can combine functionality of tools, docs search in your prompts and invent great usage scenarios for your VictoriaTraces instance.
And please note the fact that the quality of the MCP Server and its responses depends very much on the capabilities of your client and the quality of the model you are using.

You can also combine the MCP server with other observability or doc search MCP Servers and get even more powerful results.

## Requirements

- [VictoriaTraces](https://docs.victoriametrics.com/victoriatraces/) instance ([single-node](https://docs.victoriametrics.com/victoriatraces/) or [cluster](https://docs.victoriametrics.com/victoriatraces/cluster/)) or [VictoriaMetrics Cloud](https://docs.victoriametrics.com/victoriametrics-cloud/) account with VictoriaTraces deployments
- Go 1.25 or higher (if you want to build from source)

## Installation

### Go

```bash
go install github.com/VictoriaMetrics-Community/mcp-victoriatraces/cmd/mcp-victoriatraces@latest
```

### Binaries

Just download the latest release from [Releases](https://github.com/VictoriaMetrics-Community/mcp-victoriatraces/releases) page and put it to your PATH.

Example for Linux x86_64 (note that other architectures and platforms are also available):

```bash
latest=$(curl -s https://api.github.com/repos/VictoriaMetrics-Community/mcp-victoriatraces/releases/latest | grep 'tag_name' | cut -d\" -f4)
wget https://github.com/VictoriaMetrics-Community/mcp-victoriatraces/releases/download/$latest/mcp-victoriatraces_Linux_x86_64.tar.gz
tar axvf mcp-victoriatraces_Linux_x86_64.tar.gz
```

### Docker

You can run VictoriaTraces MCP Server using Docker.

This is the easiest way to get started without needing to install Go or build from source.

```bash
docker run -d --name mcp-victoriatraces \
  -e VT_INSTANCE_ENTRYPOINT=https://localhost:10428 \
  -e MCP_SERVER_MODE=http \
  -e MCP_LISTEN_ADDR=:8081 \
  -e MCP_AUTH_TOKEN=your-secret-token \
  -p 8081:8081 \
  ghcr.io/victoriametrics-community/mcp-victoriatraces
```

You should replace environment variables with your own parameters.

Note that the `MCP_SERVER_MODE=http` flag is used to enable Streamable HTTP mode. 
More details about server modes can be found in the [Configuration](#configuration) section.

See available docker images in [github registry](https://github.com/orgs/VictoriaMetrics-Community/packages/container/package/mcp-victoriatraces).

Also see [Using Docker instead of binary](#using-docker-instead-of-binary) section for more details about using Docker with MCP server with clients in stdio mode.


### Source Code

For building binary from source code you can use the following approach:

- Clone repo:

  ```bash
  git clone https://github.com/VictoriaMetrics-Community/mcp-victoriatraces.git
  cd mcp-victoriatraces
  ```
- Build binary from cloned source code:

  ```bash
  make build
  # after that you can find binary mcp-victoriatraces and copy this file to your PATH or run inplace
  ```
- Build image from cloned source code:

  ```bash
  docker build -t mcp-victoriatraces .
  # after that you can use docker image mcp-victoriatraces for running or pushing
  ```

### Helm

Check out [VictoriaTraces MCP Server Helm chart](https://docs.victoriametrics.com/helm/victoria-traces-mcp/) documentation for more details about installation using Helm.

## Configuration

MCP Server for VictoriaTraces is configured via environment variables:

| Variable                   | Description                                             | Required | Default | Allowed values         |
|----------------------------|---------------------------------------------------------|----|--------|------------------------|
| `VT_INSTANCE_ENTRYPOINT`   | URL to VictoriaTraces instance. Cannot be used with `VMC_API_KEY` | Yes (if you don't use `VMC_API_KEY`) | - | - |
| `VMC_API_KEY`              | [API key from VictoriaMetrics Cloud Console](https://docs.victoriametrics.com/victoriametrics-cloud/api/) to work with VictoriaTraces deployments in VictoriaMetrics Cloud. Set it to `dynamic` to take the key from the `X-VM-Cloud-Access` header of every incoming MCP request instead (only in `sse`/`http` modes). Cannot be used with `VT_INSTANCE_ENTRYPOINT` | Yes (if you don't use `VT_INSTANCE_ENTRYPOINT`) | - | - |
| `VMC_API_BASE_URL`         | Base URL of the VictoriaMetrics Cloud API | No | `https://api.victoriametrics.cloud` | - |
| `VT_INSTANCE_BEARER_TOKEN` | Authentication token for VictoriaTraces API               | No | -      | -                      |
| `VT_INSTANCE_HEADERS`      | Custom HTTP headers to send with requests (comma-separated key=value pairs) | No | -      | -                      |
| `VT_INSTANCE_CA_CERT`      | PEM-encoded CA certificate(s) to verify the TLS certificates of VictoriaTraces and the VictoriaMetrics Cloud API with, instead of the system CA bundle. Useful when mounting a CA file is not possible. Literal `\n` sequences are treated as newlines. Cannot be used with `VT_INSTANCE_CA_CERT_FILE` | No | - | - |
| `VT_INSTANCE_CA_CERT_FILE` | Path to a file with PEM-encoded CA certificate(s) to verify the TLS certificates of VictoriaTraces and the VictoriaMetrics Cloud API with, instead of the system CA bundle. The file is re-read automatically, so CA rotation does not need a restart. Cannot be used with `VT_INSTANCE_CA_CERT` | No | - | - |
| `VT_INSTANCE_INSECURE_SKIP_VERIFY` | Disable TLS certificate verification for requests to VictoriaTraces and the VictoriaMetrics Cloud API. **Warning: insecure, use only in development/testing environments, never in production.** Cannot be used with `VT_INSTANCE_CA_CERT` or `VT_INSTANCE_CA_CERT_FILE` | No | `false` | `true`, `false` |
| `MCP_PASSTHROUGH_HEADERS`  | HTTP header names to forward from incoming MCP requests to VictoriaTraces (comma-separated list). Overrides `VT_INSTANCE_HEADERS` on collision. Only applies in `sse`/`http` modes. | No | - | - |
| `VT_DEFAULT_TENANT_ID`     | Default tenant ID used when tenant is not specified in requests (format: `AccountID:ProjectID` or `AccountID`) | No       | `0:0`            | -                      |
| `MCP_SERVER_MODE`          | Server operation mode. See [Modes](#modes) for details. | No | `stdio` | `stdio`, `sse`, `http` |
| `MCP_LISTEN_ADDR`          | Address for SSE or HTTP server to listen on             | No | `localhost:8081` | -                      |
| `MCP_DISABLED_TOOLS`       | Comma-separated list of tools to disable                | No | -      | -                      |
| `MCP_HEARTBEAT_INTERVAL`   | Defines the heartbeat interval for the streamable-http protocol. <br /> It means the MCP server will send a heartbeat to the client through the GET connection, <br /> to keep the connection alive from being closed by the network infrastructure (e.g. gateways) | No | `30s`  | -                      |
| `MCP_LOG_FORMAT`           | Log output format                                                                                                                                                                                                                                                   | No | `text` | `text`, `json`         |
| `MCP_LOG_LEVEL`            | Minimum log level. `debug` also logs MCP request and result payloads                                                                                                                                                                                                | No | `info` | `debug`, `info`, `warn`, `error` |
| `MCP_STATELESS`            | Run the Streamable HTTP server in stateless mode: session IDs in the `Mcp-Session-Id` header are ignored rather than validated. Useful when the server is fronted by a proxy that injects its own session id. Only applies in `http` mode. | No | `false` | `true`, `false` |
| `MCP_DISABLE_LOCALHOST_PROTECTION` | Disable the DNS-rebinding guard that rejects a loopback request whose `Host` header is not a localhost value with 403. Needed when a same-host reverse proxy forwards requests over 127.0.0.1 while preserving the original Host header. Only applies in `http` mode. | No | `false` | `true`, `false` |
| `MCP_INSTRUCTIONS_OVERRIDE` | Text that fully replaces the default MCP server instructions sent to clients. Useful for tailoring the server to a particular instance (environment, tenants, naming conventions, etc.) | No | - | - |
| `MCP_AUTH_TOKEN`           | Bearer token for authenticating incoming MCP requests. Clients must send `Authorization: Bearer <token>`. Public paths (`/health/*`, `/metrics`, `/`, static assets) are excluded from authentication. Only applies in `sse`/`http` modes. | No | - | - |

### Modes

MCP Server supports the following modes of operation (transports):

- `stdio` - Standard input/output mode, where the server reads commands from standard input and writes responses to standard output. This is the default mode and is suitable for local servers.
- `sse` - Server-Sent Events. Server will expose the `/sse` and `/message` endpoints for SSE connections.
- `http` - Streamable HTTP. Server will expose the `/mcp` endpoint for HTTP connections.

> **Running `http` mode behind a reverse proxy such as AWS Bedrock AgentCore Runtime.**
> Some platforms terminate MCP connections and forward requests to the server over loopback.
> They inject their own `Mcp-Session-Id` header and keep the original non-localhost `Host` header.
> With default settings the server rejects those session IDs and answers `403` from the DNS-rebinding guard, so tool discovery fails.
> Set `MCP_STATELESS=true` and `MCP_DISABLE_LOCALHOST_PROTECTION=true` together with `MCP_SERVER_MODE=http`.
> Keep both disabled for direct or local use.

More info about traqnsports you can find in MCP docs:

- [Core concepts -> Transports](https://modelcontextprotocol.io/docs/concepts/transports)
- [Specifications -> Transports](https://modelcontextprotocol.io/specification/2025-03-26/basic/transports)

### Сonfiguration examples

```bash
export VT_INSTANCE_ENTRYPOINT="https://localhost:10428"

# For VictoriaMetrics Cloud (instead of VT_INSTANCE_ENTRYPOINT)
export VMC_API_KEY="<your-api-key>"

# Require clients to send "Authorization: Bearer <token>" (optional, only for sse/http modes)
export MCP_AUTH_TOKEN="your-secret-token"

# Custom headers for authentication (e.g., behind a reverse proxy)
# Expected syntax is key=value separated by commas
export VT_INSTANCE_HEADERS="<HEADER>=<HEADER_VALUE>,<HEADER>=<HEADER_VALUE>"

# Forward specific headers from incoming MCP requests to VictoriaTraces (sse/http modes only)
export MCP_PASSTHROUGH_HEADERS="X-Token,X-Access-Key"

# Server mode
export MCP_SERVER_MODE="sse"
export MCP_SSE_ADDR="0.0.0.0:8082"
```

## Endpoints

In SSE and HTTP modes the MCP server provides the following endpoints:

| Endpoint            | Description                                                                                      |
|---------------------|--------------------------------------------------------------------------------------------------|
| `/sse` + `/message` | Endpoints for messages in SSE mode (for MCP clients that support SSE)                            |
| `/mcp`              | HTTP endpoint for streaming messages in HTTP mode (for MCP clients that support Streamable HTTP) |
| `/metrics`          | Metrics in Prometheus format for monitoring the MCP server                                       |
| `/health/liveness`  | Liveness check endpoint to ensure the server is running                                          |
| `/health/readiness` | Readiness check endpoint to ensure the server is ready to accept requests                        |

## Setup in clients

### Cursor

Go to: `Settings` -> `Cursor Settings` -> `MCP` -> `Add new global MCP server` and paste the following configuration into your Cursor `~/.cursor/mcp.json` file:

```json
{
  "mcpServers": {
    "victoriatraces": {
      "command": "/path/to/mcp-victoriatraces",
      "env": {
        "VT_INSTANCE_ENTRYPOINT": "<YOUR_VT_INSTANCE>",
        "VT_INSTANCE_BEARER_TOKEN": "<YOUR_VT_BEARER_TOKEN>",
        "VT_INSTANCE_HEADERS": "<HEADER>=<HEADER_VALUE>,<HEADER>=<HEADER_VALUE>"
      }
    }
  }
}
```

See [Cursor MCP docs](https://docs.cursor.com/context/model-context-protocol) for more info.

### Claude Desktop

Add this to your Claude Desktop `claude_desktop_config.json` file (you can find it if open `Settings` -> `Developer` -> `Edit config`):

```json
{
  "mcpServers": {
    "victoriatraces": {
      "command": "/path/to/mcp-victoriatraces",
      "env": {
        "VT_INSTANCE_ENTRYPOINT": "<YOUR_VT_INSTANCE>",
        "VT_INSTANCE_BEARER_TOKEN": "<YOUR_VT_BEARER_TOKEN>",
        "VT_INSTANCE_HEADERS": "<HEADER>=<HEADER_VALUE>,<HEADER>=<HEADER_VALUE>"
      }
    }
  }
}
```

See [Claude Desktop MCP docs](https://modelcontextprotocol.io/quickstart/user) for more info.

### Claude Code

Run the command:

```sh
claude mcp add victoriatraces -- /path/to/mcp-victoriatraces \
  -e VT_INSTANCE_ENTRYPOINT=<YOUR_VT_INSTANCE> \
  -e VT_INSTANCE_BEARER_TOKEN=<YOUR_VT_BEARER_TOKEN> \
  -e VT_INSTANCE_HEADERS="<HEADER>=<HEADER_VALUE>,<HEADER>=<HEADER_VALUE>"
```

See [Claude Code MCP docs](https://docs.anthropic.com/en/docs/agents-and-tools/claude-code/tutorials#set-up-model-context-protocol-mcp) for more info.

### Codex

Codex CLI and the IDE extension use the same MCP configuration file: `~/.codex/config.toml`
(or `.codex/config.toml` in a trusted project).

Run the command:

```sh
codex mcp add victoriatraces \
  --env VT_INSTANCE_ENTRYPOINT=<YOUR_VT_INSTANCE> \
  --env VT_INSTANCE_BEARER_TOKEN=<YOUR_VT_BEARER_TOKEN> \
  --env VT_INSTANCE_HEADERS="<HEADER>=<HEADER_VALUE>,<HEADER>=<HEADER_VALUE>" \
  -- /path/to/mcp-victoriatraces
```

Or add the following to your Codex `~/.codex/config.toml` file:

```toml
[mcp_servers.victoriatraces]
command = "/path/to/mcp-victoriatraces"

[mcp_servers.victoriatraces.env]
VT_INSTANCE_ENTRYPOINT = "<YOUR_VT_INSTANCE>"
VT_INSTANCE_BEARER_TOKEN = "<YOUR_VT_BEARER_TOKEN>"
VT_INSTANCE_HEADERS = "<HEADER>=<HEADER_VALUE>,<HEADER>=<HEADER_VALUE>"
```

If you run the server in Streamable HTTP mode, you can register it with:

```sh
codex mcp add victoriatraces --url http://localhost:8081/mcp
```

See [Codex MCP docs](https://developers.openai.com/codex/mcp) for more info.

### OpenCode

Add the following to your OpenCode config file in `~/.config/opencode/opencode.json`:

```json
{
  "mcp": {
    "victoriatraces": {
      "type": "local",
      "command": ["/path/to/mcp-victoriatraces"],
      "enabled": true,
      "environment": {
        "VT_INSTANCE_ENTRYPOINT": "<YOUR_VT_INSTANCE>",
        "VT_INSTANCE_BEARER_TOKEN": "<YOUR_VT_BEARER_TOKEN>",
        "VT_INSTANCE_HEADERS": "<HEADER>=<HEADER_VALUE>,<HEADER>=<HEADER_VALUE>"
      }
    }
  }
}
```

See [OpenCode MCP docs](https://opencode.ai/docs/mcp-servers/) for more info.

### Visual Studio Code

Add this to your VS Code MCP config file:

```json
{
  "servers": {
    "victoriatraces": {
      "type": "stdio",
      "command": "/path/to/mcp-victoriatraces",
      "env": {
        "VT_INSTANCE_ENTRYPOINT": "<YOUR_VT_INSTANCE>",
        "VT_INSTANCE_BEARER_TOKEN": "<YOUR_VT_BEARER_TOKEN>",
        "VT_INSTANCE_HEADERS": "<HEADER>=<HEADER_VALUE>,<HEADER>=<HEADER_VALUE>"
      }
    }
  }
}
```

See [VS Code MCP docs](https://code.visualstudio.com/docs/copilot/chat/mcp-servers) for more info.

### Zed

Add the following to your Zed config file:

```json
  "context_servers": {
    "victoriatraces": {
      "command": {
        "path": "/path/to/mcp-victoriatraces",
        "args": [],
        "env": {
          "VT_INSTANCE_ENTRYPOINT": "<YOUR_VT_INSTANCE>",
          "VT_INSTANCE_BEARER_TOKEN": "<YOUR_VT_BEARER_TOKEN>",
          "VT_INSTANCE_HEADERS": "<HEADER>=<HEADER_VALUE>,<HEADER>=<HEADER_VALUE>"
        }
      },
      "settings": {}
    }
  }
}
```

See [Zed MCP docs](https://zed.dev/docs/ai/mcp) for more info.

### JetBrains IDEs

- Open `Settings` -> `Tools` -> `AI Assistant` -> `Model Context Protocol (MCP)`.
- Click `Add (+)`
- Select `As JSON`
- Put the following to the input field:

```json
{
  "mcpServers": {
    "victoriatraces": {
      "command": "/path/to/mcp-victoriatraces",
      "env": {
        "VT_INSTANCE_ENTRYPOINT": "<YOUR_VT_INSTANCE>",
        "VT_INSTANCE_BEARER_TOKEN": "<YOUR_VT_BEARER_TOKEN>",
        "VT_INSTANCE_HEADERS": "<HEADER>=<HEADER_VALUE>,<HEADER>=<HEADER_VALUE>"
      }
    }
  }
}
```

### Windsurf

Add the following to your Windsurf MCP config file.

```json
{
  "mcpServers": {
    "victoriatraces": {
      "command": "/path/to/mcp-victoriatraces",
      "env": {
        "VT_INSTANCE_ENTRYPOINT": "<YOUR_VT_INSTANCE>",
        "VT_INSTANCE_BEARER_TOKEN": "<YOUR_VT_BEARER_TOKEN>",
        "VT_INSTANCE_HEADERS": "<HEADER>=<HEADER_VALUE>,<HEADER>=<HEADER_VALUE>"
      }
    }
  }
}
```

See [Windsurf MCP docs](https://docs.windsurf.com/windsurf/mcp) for more info.

### Using Docker instead of binary

You can run VictoriaTraces MCP Server using Docker instead of local binary.

You should replace run command in configuration examples above in the following way:

```
{
  "mcpServers": {
    "victoriatraces": {
      "command": "docker",
        "args": [
          "run",
          "-i", "--rm",
          "-e", "VT_INSTANCE_ENTRYPOINT",
          "-e", "VT_INSTANCE_BEARER_TOKEN",
          "-e", "VT_INSTANCE_HEADERS",
          "ghcr.io/victoriametrics-community/mcp-victoriatraces",
        ],
      "env": {
        "VT_INSTANCE_ENTRYPOINT": "<YOUR_VT_INSTANCE>",
        "VT_INSTANCE_BEARER_TOKEN": "<YOUR_VT_BEARER_TOKEN>",
        "VT_INSTANCE_HEADERS": "<HEADER>=<HEADER_VALUE>,<HEADER>=<HEADER_VALUE>"
      }
    }
  }
}
```

## Usage

After [installing](#installation) and [configuring](#setup-in-clients) the MCP server, you can start using it with your favorite MCP client.

You can start dialog with AI assistant from the phrase:

```
Use MCP VictoriaTraces in the following answers
```

But it's not required, you can just start asking questions and the assistant will automatically use the tools and documentation to provide you with the best answers.

### Toolset

MCP VictoriaTraces provides numerous tools for interacting with your VictoriaTraces instance.

Here's a list of available tools:

| Tool            | Description                                      |
|-----------------|--------------------------------------------------|
| `documentation` | Search in embedded VictoriaTraces documentation  |
| `services`      | List of all traced services                      |
| `service_names` | Get all the span names (operations) of a service |
| `traces`        | Query traces                                     |
| `trace`         | Get trace info by trace ID                       |
| `dependencies`  | Query the service dependency graph               |

#### VictoriaMetrics Cloud

Additional tools available for [VictoriaMetrics Cloud](https://docs.victoriametrics.com/victoriametrics-cloud/) deployments (with `VMC_API_KEY` parameter).
In this mode every VictoriaTraces tool except `documentation` takes a required `deployment_id` argument with the ID of the VictoriaTraces deployment to work with,
and the MCP server uses an access token of that deployment to query it: a read-only token without a tenant, or a read-write one when the deployment has no such read-only token.
Create a read-only access token for the deployment to keep write credentials out of the MCP server.

| Tool              | Description                                       |
|-------------------|---------------------------------------------------|
| `deployments`     | List of VictoriaTraces deployments                |
| `access_tokens`   | List of access tokens of a deployment             |
| `tiers`           | List of VictoriaTraces deployment tiers           |
| `regions`         | List of regions                                   |
| `cloud_providers` | List of cloud providers                           |
| `rule_filenames`  | List of alerting and recording rules files of a deployment |
| `rule_file`       | Content of an alerting and recording rules file of a deployment |

### Prompts

The server includes pre-defined prompts for common tasks.

These are just examples at the moment, the prompt library will be added to in the future:

| Prompt          | Description                                             |
|-----------------|---------------------------------------------------------|
| `documentation` | Search VictoriaTraces documentation for specific topics |

## FAQ

### How to use one MCP server instance for several VictoriaTraces instances?

Set `MCP_PASSTHROUGH_HEADERS` on the MCP server and put [vmauth with header-based routing](https://docs.victoriametrics.com/victoriametrics/vmauth/#routing-by-header) in front of your VictoriaTraces instances.
Each MCP client then sends its own header value in its config, and vmauth routes the request to the matching instance.

### Which headers win when the same header is set in several places?

Headers listed in `MCP_PASSTHROUGH_HEADERS` override the same headers from `VT_INSTANCE_HEADERS`.
A forwarded `Authorization` header also replaces the one built from `VT_INSTANCE_BEARER_TOKEN`.

The `AccountID` and `ProjectID` headers are the exception. The server always sets them from the `tenant` tool argument or from `VT_DEFAULT_TENANT_ID`, so forwarding them from the client has no effect.

## Roadmap
 
- [ ] Implement multitenant version of MCP (that will support several deployments)
- [x] Add service graph tool after release of [this feature](https://github.com/VictoriaMetrics/VictoriaTraces/pull/52) (see [the PR](#7))

## Disclaimer

AI services and agents along with MCP servers like this cannot guarantee the accuracy, completeness and reliability of results.
You should double check the results obtained with AI.

The quality of the MCP Server and its responses depend very much on the capabilities of your client and the quality of the model you are using.

## Contributing

Contributions to the MCP VictoriaTraces project are welcome! 

Please feel free to submit issues, feature requests, or pull requests.
