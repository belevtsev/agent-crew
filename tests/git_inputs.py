"""Read what the Git tests take from each client's package, and decide which clients they must repeat."""

import re

from tools import build

SCRIPTS = ("candidate.sh", "push-scope.sh")
GUIDES = ("direct-git.md", "isolated-git.md", "review.md")


def git_inputs(payload):
    """Map each client to its scripts and to the shell blocks of its guides.

    A test that runs only `clients_to_run` must read nothing else that differs by client.
    """
    return {client: {
        **{name: payload[f"{client}/skills/coding-team/scripts/{name}"] for name in SCRIPTS},
        **{name: re.findall(r"```sh\n(.*?)\n```",
                            payload[f"{client}/skills/coding-team/references/{name}"].decode(), re.S)
           for name in GUIDES},
    } for client in build.PLATFORMS}


def clients_to_run(inputs):
    """Return the first client when every client gets the same inputs, otherwise all of them."""
    first, *others = inputs
    return [first] if all(inputs[client] == inputs[first] for client in others) else [first, *others]
