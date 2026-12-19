# Vignette

A web application
to manage, store, and annotate images collaboratively.
Built in [Go](https://go.dev/).

## Goals

- Store and organize images in collections
- Annotate images with boxes, polygons, image-wise labels, and
  custom meta-data
- Filter and sort images using a custom search syntax

## Features

- Web frontend
- HTTP/REST API
- Authenticate users thourgh OAuth
- Role-Based Access Control (RBAC)

## Usage

This application stores meta and raw-data on a SQLite database
stored on the local filesystem. For example, set its path to:

``` sh
VNT_LOCAL_ARTEFACT_PATH=/home/user/.cache/vignette
```

Next, define a URI where raw images will be stored. 
For instance, to store images on the local file-system, use:

``` sh
VNT_IMAGES_URI=file:///home/user/.cache/vignette/images
```

Next, you must define initial credentials for the admin user, e.g.

``` sh
VNT_INITIAL_ADMIN_EMAIL=user@mail.com
VNT_INITIAL_ADMIN_PASSWORD=sup3rs3cre7p455w0rd
```

Last, launch the server with:

``` sh
vignette serve
```

## Building

To build the binary, run

``` sh
go build .
```

To build using nix:

``` sh
nix build .#app
```

### Ingesting images from a local directory

Aside from the HTTP/REST endpoints, we
provide basic CLI functions to get started quickly.

First, create a new collection that will hold images:

``` sh
./vignette create-collection my-new-collection
```

### Run web server

You may then launch the web server on port `8001` with:

``` sh
./vignette serve -p 8001
```

## Development dependencies

To (re)-generate the HTTP endpoints, you will need
`oapi-codegen` version `>=2.5.1`.

Last, CSS must be generated using `tailwindcss` version `4`.

All other dependencies are bundled in this repository
as javascript files.

Optionally, we provide a [Nix Flake](https://nixos.wiki/wiki/Flakes)
that provides a development environment (dev-shell)
with all requirements included.

