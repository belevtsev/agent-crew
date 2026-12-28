"""Reserve checkpoint writers before inference and publish finished reports exclusively."""

from contextlib import contextmanager
import json
import os
from pathlib import Path
import sys
from tempfile import TemporaryDirectory


@contextmanager
def reserve(path: Path):
    path.parent.mkdir(parents=True, exist_ok=True)
    partial = path.with_suffix(".partial.jsonl")
    with TemporaryDirectory(dir=path.parent, prefix=".run-") as temporary:
        staged = Path(temporary) / path.name
        with staged.open("x", encoding="utf-8") as output:
            # Probe the same link operation and destination filesystem as
            # publication. A collision fails before cleanup or client launch.
            probe = path.parent / f"{staged.parent.name}.probe"
            os.link(staged, probe)
            probe.unlink()
            # One writer owns the checkpoint for the entire attempt. Keep
            # observations on interruption, even before the first case ends.
            with partial.open("x", encoding="utf-8") as stream:
                if os.path.lexists(path):
                    partial.unlink()
                    raise FileExistsError

                def checkpoint(record):
                    stream.write(json.dumps(record, sort_keys=True) + "\n")
                    stream.flush()

                def publish(report):
                    json.dump(report, output, indent=2, sort_keys=True)
                    output.write("\n")
                    output.flush()
                    # A hard link is atomic and fails if a concurrent writer
                    # created the destination. Never replace a prior result.
                    os.link(staged, path)
                    partial.unlink()

                yield checkpoint, publish


def development_run(args, collect, identity):
    try:
        with reserve(args.output) as (args.checkpoint, publish):
            # Only the coordinated release runner checks both packages and
            # collects a complete pair on an explicitly approved revision.
            report, status = collect(args, {**identity, "producer_commit": None})
            publish(report)
            return status
    except OSError:
        print("Unable to reserve or write a new report.", file=sys.stderr)
        return 2
