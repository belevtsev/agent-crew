"""Run both paid suites for one client on a reviewed revision in a fresh directory."""

import argparse
from pathlib import Path
import sys

import check_evidence
import live_coverage
import live_eval
from accounting import Attempt
from report_output import reserve


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--live", action="store_true", required=True)
    parser.add_argument("--client", choices=tuple(check_evidence.CLIENTS), required=True)
    parser.add_argument("--commit", required=True)
    parser.add_argument("--auth", choices=("env", "profile", "project"), required=True)
    parser.add_argument("--profile", type=Path)
    parser.add_argument("--candidate", type=Path, required=True)
    parser.add_argument("--baseline", type=Path, required=True)
    parser.add_argument("--reports", type=Path, required=True)
    parser.add_argument("--limit", required=True)
    parser.add_argument("--main-timeout", required=True)
    parser.add_argument("--coverage-timeout", required=True)
    args = parser.parse_args(argv)
    shared = [
        "--client", args.client, "--live", "--auth", args.auth, "--limit", args.limit,
        "--installer", str(args.candidate / "install.sh"),
        "--bundle", str(args.candidate / "agent-crew.tar.gz"),
    ]
    if args.profile:
        shared.extend(("--profile", str(args.profile)))
    main_args = live_eval.args_for([
        *shared, "--suite", "full", "--timeout", args.main_timeout,
        "--baseline-installer", str(args.baseline / "install.sh"),
        "--baseline-bundle", str(args.baseline / "agent-crew.tar.gz"),
        "--output", str(args.reports / f"{args.client}.json"),
    ])
    coverage_args = live_coverage.arguments([
        *shared, "--timeout", args.coverage_timeout,
        "--output", str(args.reports / f"{args.client}-coverage.json"),
    ])
    try:
        identity = check_evidence.release_producer(args.commit, args.candidate, args.baseline, args.reports)
        check_evidence.checked_assets(args.candidate, args.baseline, check_evidence.source_roles(), args.commit)
        args.reports.mkdir(mode=0o700)
        attempt = Attempt(args.reports, args.client, identity)
        main_args.attempt = coverage_args.attempt = attempt
        with (
            reserve(main_args.output) as (main_args.checkpoint, publish_main),
            reserve(coverage_args.output) as (coverage_args.checkpoint, publish_coverage),
        ):
            main_report, status = live_eval.collect(main_args, identity)
            if status:
                main_args.checkpoint(main_report)
                return status
            coverage_report, status = live_coverage.collect(coverage_args, identity)
            if status:
                coverage_args.checkpoint(coverage_report)
                return status
            publish_main(main_report)
            publish_coverage(coverage_report)
            attempt.path.unlink(missing_ok=True)
    except check_evidence.InvalidEvidence as exc:
        print(f"collect_release: {exc}", file=sys.stderr)
        return 2
    except (OSError, ValueError, KeyError, TypeError):
        print("collect_release: release_inputs_or_outputs_unavailable", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
