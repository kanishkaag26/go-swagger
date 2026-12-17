### Options

[Common options](./reference/codegen_options)

### Output format

By default, the generated CLI prints the responses as JSON.
Use the `--output` (or `-o`) flag to print them as YAML instead:

```sh
my-cli --hostname localhost:8080 items listItems --output yaml
```

The supported values are `json` (default) and `yaml`. The format may also be set with the `output` key of the CLI config file.

Specs that consume or produce `application/x-yaml` are supported: the CLI sends and decodes YAML payloads
using the JSON names of the fields.

### Examples

A complete commented example is presented [on the examples doc site][cli-example].

The [dockerctl][dockerctl] repo contains an example that produces a `dockerctl` client interacting with the docker API.

[cli-example]: https://goswagger.io/examples/guides/clients-and-cli/cli-client/
[dockerctl]: https://github.com/go-swagger/dockerctl
