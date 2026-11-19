# Odoo Dev Tool (odv)

All in one tool for Odoo development.

## Usage

### Installation

To install, run: `go install`. Make sure to have go installed locally and have the proper path variables set.

### Configuration

The configuration is determined by the `~/.odvrc` file. The default configuration is as follows:

```toml
[odoo]
path = "."

[repositories]
.workspace = ".workspace"
odoo       = "odoo"
enterprise = "enterprise"
upgrade    = "upgrade"
```

The `odoo.path` setting is the path to your Odoo installation and supports environment variables such as `$ODOO_HOME`. The `repositories` section defines the repositories that will be used for development. The key is the name of the repository and the value is the path to the repository relative to the Odoo home directory.

## Features

### Git

The git features assume that your Odoo, Enterprise, Upgrade and Workspace repositories are all in `odoo_home`. Pull only accepts version branches, while rebase doesn't accept them. Version branches are the base versions for development, such as master, saas-19.2, 18.0...

### Utils

The kill-odoo command will find the process running on the Odoo default port (8069) and kill it (port can be changed in the configuration).
