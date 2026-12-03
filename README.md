[![Project Graduated](https://docs.outscale.com/fr/userguide/_images/Project-Graduated-green.svg)](https://docs.outscale.com/en/userguide/Open-Source-Projects.html) [![](https://dcbadge.limes.pink/api/server/HUVtY5gT6s?style=flat\&theme=default-inverted)](https://discord.gg/HUVtY5gT6s)

# Outscale SDK for Golang

<p align="center">
  <img alt="Outscale SDK Go" src="https://img.icons8.com/?size=100&id=2866&format=png&color=000000" width="100px">
</p>

---

## 🌐 Links

* Documentation: [https://docs.outscale.com/en/](https://docs.outscale.com/en/)
* Go package reference: [https://pkg.go.dev/github.com/outscale/osc-sdk-go/v3](https://pkg.go.dev/github.com/outscale/osc-sdk-go/v3)
* Project repository: [https://github.com/outscale/osc-sdk-go](https://github.com/outscale/osc-sdk-go)
* OUTSCALE website: [https://outscale.com/](https://outscale.com/)
* Join our community on [Discord](https://discord.gg/HUVtY5gT6s)

---

## 📄 Table of Contents

* [Overview](#-overview)
* [Requirements](#-requirements)
* [Installation](#-installation)
* [Usage](#-usage)
* [Examples](#-examples)
* [License](#-license)
* [Contributing](#-contributing) 

---

## 🧭 Overview

**Outscale SDK for Golang** (`osc-sdk-go`) is the official Go SDK to interact with the OUTSCALE APIs.

It provides:

* A typed Go client for OUTSCALE cloud APIs.
* Helpers to build and send requests.
* Integration that fits naturally into existing Go applications and tooling.

You will need an OUTSCALE account and API credentials to use this SDK.

---

## ✅ Requirements

* Go 1.26+.
* Access to the OUTSCALE API (valid access key / secret key or basic auth).
* Network access to OUTSCALE API endpoints.

---

## ⚙ Installation

Each Outscale service has its own package.

* osc (Outscale IAAS: Nets, VMs, ...):
```bash
go get github.com/outscale/osc-sdk-go/services/osc/v3
```

* oos (Object storage):
```bash
go get github.com/outscale/osc-sdk-go/services/oos/v3
```

* oks (Kubernetes as a service):
```bash
go get github.com/outscale/osc-sdk-go/services/oks/v3
```

---

## 🚀 Usage

Once the package is installed, you can start calling the API.

A high-level example flow:

1. Import the SDK in your Go file.
  ```golang
  import "github.com/outscale/osc-sdk-go/services/osc/v3"
  ```
2. Build a profile (region, credentials, etc.).
  ```golang
  p, err := profile.New()
  if err != nil {
    [...]
  }
  ```
3. Create a new API client from this profile.
  ```golang
  client, err := osc.NewClient(p)
  if err != nil {
    [...]
  }
  ```
4. Call the desired operation (for example, reading VMs, volumes, or networking resources).
  ```golang
  resp, err := client.ReadVms(ctx, osc.ReadVmsRequest{Filters: nil})
  if err != nil {
    [...]
  }
  ```
5. Handle the response and errors as in any standard Go program.

Refer to the [pkg.go.dev reference documentation](https://pkg.go.dev/github.com/outscale/osc-sdk-go/v3) for more details.

---

## 💡 Examples

The repository includes examples in [`services/osc/examples/`](services/osc/examples/) and [`services/oks/examples/`](services/oks/examples/) to help you get started quickly.

You will find examples showing how to:

* Initialize a client.
* Authenticate against the OUTSCALE API.
* Perform common operations on compute, network, and storage resources.
* Handle responses and errors in idiomatic Go.

We recommend starting from these examples and adapting them to your own use case.

---

## 📜 License

**Outscale SDK for Golang** is released under the **BSD-3-Clause** license.

© Outscale SAS

See [LICENSE](./LICENSE) for full details.

This project is compliant with [REUSE](https://reuse.software/).

---

## 🤝 Contributing

We welcome contributions!

Please read our [Contributing Guidelines](CONTRIBUTING.md) and [Code of Conduct](CODE_OF_CONDUCT.md) before submitting a pull request.
