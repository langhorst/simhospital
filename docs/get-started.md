# Get started

-   [Run your own instance of Simulated Hospital](#run-your-own-instance-of-simulated-hospital)
    *   [Download](#download)
    *   [Run with Go](#run-with-go)
    *   [Create Docker image](#create-docker-image)
    *   [Publish Docker image](#publish-docker-image)
-   [Run in Docker](#run-in-docker)
-   [Troubleshooting](#troubleshooting)
    *   [Error: cannot parse locations file: no such file or directory](#error-cannot-parse-locations-file-no-such-file-or-directory)

## Run your own instance of Simulated Hospital

You can download and run the code of Simulated Hospital. The advantage of
running Simulated Hospital this way is that you can modify the source code and
customize the tool.

Prerequisites: install [Go](https://go.dev/dl/) and
[git](https://git-scm.com/downloads). Simulated Hospital builds on Linux and
macOS, including Apple silicon. If your installed Go is older than the version
in `go.mod`, the `go` command downloads the right toolchain automatically.

### Download

Download the code into a `simhospital` local folder.

```shell
git clone https://github.com/langhorst/simhospital.git
```

`cd` into the new folder and create a local variable for the path. This will
make the next steps easier.

```shell
cd simhospital
LOCAL_DIR=$(pwd)
```

Make sure that the code builds and that the tests run:

```shell
go build ./...
go test ./...
```

### Run with Go

Run Simulated Hospital with the default arguments. From `${LOCAL_DIR}`:

```shell
go run ./cmd/simulator
```

Stop the simulator with Ctrl-C.

The default configuration files are found relative to the current directory, so
run the command from `${LOCAL_DIR}`. To run from anywhere else, set the
`local_path` argument so that Simulated Hospital knows where to find the default
configuration files:

```shell
go run ./cmd/simulator --local_path=${LOCAL_DIR}
```

Alternatively, you can set the value of all of the
[data configuration arguments](./arguments.md#data-configuration). The
`local_path` argument is not needed if you
[run Simulated Hospital in Docker](#run-in-docker).

You can also build a binary once and run it directly:

```shell
go build -o simulator ./cmd/simulator
./simulator
```

Add other command line arguments to customize the behaviour. For instance, store
the generated HL7v2 messages in a file instead of printing them on screen:

```shell
go run ./cmd/simulator \
  --output=file \
  --output_file=${LOCAL_DIR}/hl7_messages.out
```

See the full list of [command line arguments](./arguments.md).

### Create Docker image

You can create a Simulated Hospital image to run in Docker. The Docker image
already has all the paths configured, so you do not need any extra flags.

Prerequisites: install [Docker](https://www.docker.com/).

From `${LOCAL_DIR}`, build the image and tag it `simhospital`:

```shell
docker build -t simhospital .
```

The image is built for your machine's architecture, so on an Apple silicon Mac
you get a native arm64 image. To build for another platform, add for instance
`--platform linux/amd64`.

See [Run in Docker](#run-in-docker) for how to run the image in Docker.

### Publish Docker image

You can upload your image to any container registry. Tag it with the
registry's address and push it, for instance:

```shell
docker tag simhospital registry.example.com/my-team/simhospital:latest
docker push registry.example.com/my-team/simhospital:latest
```

## Run in Docker

Follow these steps to run Simulated Hospital in a Docker container:

1.  [Create a Docker image from your local code](#create-docker-image), or pull
    one from a registry that you pushed it to.

1.  Create a variable to make the next steps easier:

    ```shell
    IMAGE=simhospital
    ```

1.  Run the image:

    ```shell
    docker run --rm -it -p 8000:8000 $IMAGE
    ```

    Open the dashboard at http://localhost:8000/simulated-hospital/.

To pass command line arguments, add the command `health/simulator` followed by
the arguments:

```shell
docker run --rm -it -p 8000:8000 $IMAGE health/simulator --pathway_names=test_pathway_four_messages
```

If you want to load your own configuration files instead of the default ones,
you need to mount the files in the default locations, for instance:

```shell
docker run --rm -it -p 8000:8000 -v ABSOLUTE_PATH_TO_LOCAL_ALLERGIES_FILE:/configs/hl7_messages/allergies.csv $IMAGE health/simulator
```

Alternatively, you can copy the file somewhere else, and use the command line
arguments to point to it:

```shell
docker run --rm -it -p 8000:8000 -v ABSOLUTE_PATH_TO_LOCAL_ALLERGIES_FILE:/configs/allergies.csv $IMAGE health/simulator --allergies_file=configs/allergies.csv
```

See [the command line arguments](./arguments.md) for more configuration files
that you can use.

## Troubleshooting

### Error: cannot parse locations file: no such file or directory

The file with the locations is the first file that Simulated Hospital tries to
open. If it cannot be found, it is very likely that Simulated Hospital does not
know where to find the configuration files. When running locally with `go run`
or a built binary from outside the repository folder, set the `-local_path`
argument to tell Simulated Hospital where to find
your files.

Full error:

```shell
Cannot create Hospital Runner
error="cannot create default hospital config: cannot create Location Manager: cannot parse locations file configs/hl7_messages/locations.yml:: open configs/hl7_messages/locations.yml: no such file or directory
```
