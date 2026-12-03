> [!IMPORTANT]
> **This repository is a [*nanolized*](https://nanolize.github.io/nanolize-project-page/) rewrite of [`google/uuid`](https://github.com/google/uuid/tree/2d3c2a9cc518326daf99a383f07c4d3c44317e4d)** (`2d3c2a9c`).
> **−62.0% source tokens** (`11,600 → 4,404`; **−63.2%** source & config `11,953 → 4,404`) · **15 / 15 capabilities kept** (`scope=all`) · **53 / 53 frozen behavior checks pass** · **2 / 2 installation checks pass**
>
> 👉 **Read [`README_NANO.md`](README_NANO.md)** for full nanolization metrics, verification evidence, differences from upstream, and known gaps, or view the **[interactive verification demo](https://nanolize.github.io/nanolize-project-page/results/uuid/)**.
> The original upstream README is preserved below.

---

# uuid
The uuid package generates and inspects UUIDs based on
[RFC 9562](https://datatracker.ietf.org/doc/html/rfc9562)
and DCE 1.1: Authentication and Security Services. 

This package is based on the github.com/pborman/uuid package (previously named
code.google.com/p/go-uuid).  It differs from these earlier packages in that
a UUID is a 16 byte array rather than a byte slice.  One loss due to this
change is the ability to represent an invalid UUID (vs a NIL UUID).

###### Install
```sh
go get github.com/google/uuid
```

###### Documentation 
[![Go Reference](https://pkg.go.dev/badge/github.com/google/uuid.svg)](https://pkg.go.dev/github.com/google/uuid)

Full `go doc` style documentation for the package can be viewed online without
installing this package by using the GoDoc site here: 
https://pkg.go.dev/github.com/google/uuid
