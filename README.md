# fixowner

Recursively reset file ownership...safely!

## Introduction

Securely resetting ownership over whole directory trees can be challenging when
path components could be adversarial symlinks to unexpected places.
Changing file ownership away from `root` requires root permissions.
Following a naughty symlink during the ownership change can therefore break
local system security through ownership changes on unexpected system files or
directories. It's also not enough to check that the path is free of such
symlinks in advance--they can be changed during the recursive operation (a
case of [TOCTOU](https://en.wikipedia.org/wiki/Time-of-check_to_time-of-use)).
For a more fun explanation, see
[this blog post](https://buildkite.com/resources/blog/paved-with-good-intentions-the-story-of-fix-buildkite-agent-builds-permissions/).

This tool provides a way to change file ownership that is resilient to these
problems. It is based on an earlier version in Elastic CI Stack for AWS.

## Parameters

- `root` - An absolute path all ownership changes happen within.
  It must not have any adversarial symlinks as path components.
- `path` - A path within `root` that could have adversarial symlinks as path
  components. Following sych symlinks won't escape `root`, even if the path
  components are overwritten during execution of `fixowner`.

## Installation

You can download a binary from a
[release on GitHub](https://github.com/buildkite/fixowner/releases).

Alternatively, you can build and install the latest version with Go:

```shell
go install github.com/buildkite/fixowner@latest
```

This will typically install it to `~/go/bin/fixowner`. You can install it to
a more useful path such as `/usr/local/bin` with a command such as:

```shell
sudo install ~/go/bin/fixowner /usr/local/bin
```

You may want to allow `fixowner` to be executed by unprivileged users. There
are two usual methods:

1.  The `setuid` attribute combined with `root` ownership. After installing to
    `/usr/local/bin` this can be set with:

    ```shell
    sudo chmod u+s /usr/local/bin/fixowner
    ```

    `fixowner` can then be run directly by unprivileged users but will be able to
    perform file ownership changes.

2.  A `sudoers` rule. This is a more targeted way of allowing specific users to
    `sudo` specific commands. An example configuration file, typically placed in
    `/etc/sudoers.d/`:

    ```plain
    buildkite-agent ALL=NOPASSWD: /usr/local/bin/fixowner
    ```

    With this, the `buildkite-agent` user can execute `sudo fixowner ...` without
    providing a password.

## Configuration

The config file is `/etc/fixowner.yaml`.

**It must be owned by root:root and not be world-writable**.
You can check this is the case with `ls -l /etc/fixowner.yaml`:

```console
$ ls -l /etc/fixowner.yaml
-rw-r--r-- 1 root root 41 Nov  4 15:51 /etc/fixowner.yaml
```

(note that it prints `-rw-r--r--` and `root root`).
You can restore these properties with:

```shell
sudo chown root:root /etc/fixowner.yaml
sudo chmod 644 /etc/fixowner.yaml
```

Here are some example configurations:

```yaml
# The original use case: restoring ownership over build directories where
# a job has run inside Docker, and written files with root permissions.
allow:
  - # Reset everything in any directory three layers deep in the standard
    # builds directory.
    # Ensure symlinks in the path don't escape this root path:
    root: "/var/lib/buildkite-agent/builds"
    # The path within the root to start fixing from must have exactly
    # three components, but they can be arbitrary:
    path: "*/*/*"
    # Note that any of the `path` components could be symlinks! But they
    # must point within `root` to have any effect.
    # Reset owner to the user "buildkite-agent", and owning group to
    # the primary group of "buildkite-agent":
    user: buildkite-agent
```

```yaml
allow:
  - # Rule to allow resetting ownership on anything in /home/josh.
    # Don't allow symlinks to escape from /home/josh:
    root: "/home/josh"
    # Start fixing at any arbitrary path within /home/josh:
    path: "**"
    # Reset the user to "josh" and the "group" to staff.
    user: josh
    group: staff
```

```yaml
allow:
  - # Fix permissions in /var/www.
    root: "/var/www"
    # Only allow fixing to start from the top of /var/www.
    path: "."
    # Set the owner to the "www-data" user.
    user: www-data
```

The configuration is a YAML document that currently only supports one attribute:
`allow`. `allow` is a list of rules. The first matching rule is used.

Each rule has these attributes:

Attribute | Type          | Description
---       | ---           | ---
`root`    | string        | Required - an absolute path all ownership changes happen within. It must not have any adversarial symlinks as path components. It can be a glob pattern that matches multiple allowed roots.
`path`    | string        | Required - a glob pattern that allows the command to target subpaths within the root. Note that adversarial symlinks may lead to ownership changes outside of `path`, but still within `root`.
`user`    | string or int | Required - The user who will be made owner when the command is run with a matching root and path. Can be a user name or UID.
`group`   | string or int | Optional - The group who will be made group owner when the command is run with a matching root and path. Can be a group name or GID. If not provided, the primary group of `user` is used.

### Usage

`fixowner` requires two arguments: `root` and `path`. These must match
an allowed rule in the configuration.

Some example invocations (that correspond with the example configurations):

```shell
# Reset ownership on everything in a particular pipeline build directory
# (Note the space between the root and the path!)
sudo fixowner /var/lib/buildkite-agent/builds agent47/stargoose/test-pipeline

# Reset ownership on tmp within /home/josh
sudo fixowner /home/josh tmp

# Reset ownership on the whole /var/www directory.
sudo fixowner /var/www .
```
