#!/usr/bin/env python3
"""Run bounded model checking and real-code probes without editing product files."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import time
import urllib.request

SKILL = Path(__file__).resolve().parents[1]
ROOT = SKILL.parents[2]
JAR_SHA = "936a262061c914694dfd669a543be24573c45d5aa0ff20a8b96b23d01e050e88"
JAR_URL = "https://github.com/tlaplus/tlaplus/releases/download/v1.7.4/tla2tools.jar"
IMAGE = "public.ecr.aws/docker/library/postgres@sha256:721873c34ceb9f8d8fc265984940dc982404c105f19ad51be9fdc5970a6080ea"


def run(args, **kwargs):
    return subprocess.run(args, cwd=ROOT, text=True, stdout=subprocess.PIPE,
                          stderr=subprocess.STDOUT, timeout=180, **kwargs)


def replace_once(source, old, new):
    if source.count(old) != 1:
        raise RuntimeError(f"Source no longer matches scheduling/mutation anchor: {old!r}")
    return source.replace(old, new, 1)


def model_check(work, jar, mutation=None):
    directory = work / ("model-" + (mutation or "baseline"))
    directory.mkdir()
    shutil.copy(SKILL / "Approval.tla", directory)
    cfg = (SKILL / "Approval.cfg").read_text()
    if mutation:
        cfg = replace_once(cfg, f"{mutation} = TRUE", f"{mutation} = FALSE")
    (directory / "Approval.cfg").write_text(cfg)
    result = run(["java", "-XX:+UseParallelGC", "-Xmx512m", "-cp", str(jar),
                  "tlc2.TLC", "-workers", "1", "-seed", "1", "-fp", "0",
                  "-metadir", str(directory / "states"), str(directory / "Approval.tla")])
    (directory / "output.log").write_text(result.stdout)
    if mutation:
        marker = {"GuardPending": "Invariant FirstDecisionWins is violated",
                  "ReadAfterRegister": "Deadlock reached",
                  "TimeoutReadsWinner": "Invariant NoUnapprovedReturn is violated",
                  "TurboRequiresWin": "Invariant NoUnapprovedReturn is violated"}[mutation]
        if result.returncode == 0 or marker not in result.stdout:
            raise RuntimeError(f"Mutation {mutation} did not fail as expected:\n{result.stdout}")
        print(f"PASS: TLC rejects {mutation}=FALSE ({marker})", flush=True)
    else:
        if result.returncode or "Model checking completed. No error has been found." not in result.stdout:
            raise RuntimeError(result.stdout)
        print(result.stdout, flush=True)


def probe(work, port, mutation=None, label=None):

    directory = work / ("probe-" + (label or mutation or "baseline"))
    directory.mkdir()
    original = ROOT / "intercept/intercept.go"
    source = original.read_text()
    source = replace_once(source, "ch := i.pending.add(pendingID)",
                          "if FormalBeforeRegister != nil { FormalBeforeRegister(pendingID) }\n\tch := i.pending.add(pendingID)")
    timeout_update = ('resolved, err := i.db.ResolveIntercept(pendingID, "timeout", action, '
                      '"approval timed out, applying timeout policy", "system")')
    source = replace_once(source, timeout_update,
                          "if FormalBeforeTimeout != nil { FormalBeforeTimeout(pendingID) }\n\t\t\t" + timeout_update)
    turbo_accept = "func (i *Interceptor) turboAccept(pendingID int64) error {\n"
    source = replace_once(source, turbo_accept,
                          turbo_accept + "\tif FormalBeforeTurbo != nil { FormalBeforeTurbo(pendingID) }\n")
    source += ("\nvar FormalBeforeRegister func(int64)\nvar FormalBeforeTimeout func(int64)\n"
               "var FormalBeforeTurbo func(int64)\n")
    if mutation == "ReadAfterRegister":
        source = replace_once(source, 'saved.Status != "pending" {', 'false {')
    elif mutation == "TimeoutReadsWinner":
        source = replace_once(source, "if !resolved {\n\t\t\t\tdetail, err := i.db.GetInterceptDetail(pendingID)",
                              "if !resolved {\n\t\t\t\treturn allowed\n\t\t\t}\n\t\t\tif false {\n\t\t\t\tdetail, err := i.db.GetInterceptDetail(pendingID)")
    elif mutation == "TurboRequiresWin":
        source = replace_once(source, "\tif !covers {\n\t\treturn db.ErrTurboNotApplied\n\t}\n\treturn i.decide(pendingID, true, true, \"\", \"\")",
                              "\t_ = covers\n\t_ = i.decide(pendingID, true, true, \"\", \"\")\n\treturn nil")
    replacement = directory / "intercept.go"
    replacement.write_text(source)
    overlay = {str(original): str(replacement)}
    if mutation == "GuardPending":
        path = ROOT / "db/intercept_detail.go"
        replacement = directory / "intercept_detail.go"
        replacement.write_text(replace_once(path.read_text(), "WHERE id=$1 AND status='pending'", "WHERE id=$1"))
        overlay[str(path)] = str(replacement)
    overlay_path = directory / "overlay.json"
    overlay_path.write_text(json.dumps({"Replace": overlay}))
    database = (label or mutation or "baseline").lower()

    command = run(["docker", "exec", work.name, "createdb", "-U", "postgres", database])
    if command.returncode:
        raise RuntimeError(command.stdout)
    env = dict(os.environ, ARTEX_FORMAL_DSN=f"postgres://postgres:formal@127.0.0.1:{port}/{database}?sslmode=disable")
    result = run(["go", "run", "-overlay", str(overlay_path), str(SKILL / "scripts/probe.go")], env=env)
    (directory / "output.log").write_text(result.stdout)
    if mutation:
        marker = {"GuardPending": "FIRST_DECISION_CHANGED:",
                  "ReadAfterRegister": "LOST_EARLY_DECISION:",
                  "TimeoutReadsWinner": "NO_UNAPPROVED_RETURN:",
                  "TurboRequiresWin": "NO_UNAPPROVED_RETURN:"}[mutation]
        if result.returncode == 0 or marker not in result.stdout:
            raise RuntimeError(f"Real-code mutation {mutation} did not fail as expected:\n{result.stdout}")
        print(f"PASS: actual Go mutation {mutation} rejected ({marker})", flush=True)
    else:
        if result.returncode:
            raise RuntimeError(result.stdout)
        print(result.stdout, flush=True)


def main():

    record = json.loads((SKILL / "coverage.json").read_text())
    for file, digest in record["sha256"].items():
        if hashlib.sha256((ROOT / file).read_bytes()).hexdigest() != digest:
            raise RuntimeError(f"STALE COVERAGE: review {file} against the model and probes; see SKILL.md")
    for executable in ("java", "go", "docker"):
        if not shutil.which(executable):
            raise RuntimeError(f"Missing {executable}; see SKILL.md prerequisites")
    cache = Path(os.environ.get("XDG_CACHE_HOME", Path.home() / ".cache")) / "artex-formal"
    cache.mkdir(parents=True, exist_ok=True)
    jar = cache / "tla2tools-1.7.4.jar"
    if not jar.exists():
        with urllib.request.urlopen(JAR_URL, timeout=60) as response:
            data = response.read()
        if hashlib.sha256(data).hexdigest() != JAR_SHA:
            raise RuntimeError("Downloaded TLC JAR checksum mismatch")
        jar.write_bytes(data)
    if hashlib.sha256(jar.read_bytes()).hexdigest() != JAR_SHA:
        raise RuntimeError("TLC JAR checksum mismatch")

    mutations = ("GuardPending", "ReadAfterRegister", "TimeoutReadsWinner", "TurboRequiresWin")

    self_test = sys.argv[1:] == ["--self-test"]
    if sys.argv[1:] and not self_test:
        raise RuntimeError("Usage: check.py [--self-test]")
    with tempfile.TemporaryDirectory(prefix="artex-formal-") as temporary:
        work = Path(temporary)
        container_attempted = False
        try:
            model_check(work, jar)
            if self_test:
                for mutation in mutations:
                    model_check(work, jar, mutation)
            container_attempted = True
            started = run(["docker", "run", "--detach", "--name", work.name,
                           "--publish", "127.0.0.1::5432", "--env", "POSTGRES_PASSWORD=formal",
                           "--tmpfs", "/var/lib/postgresql/data", IMAGE])
            if started.returncode:
                raise RuntimeError(started.stdout)
            for _ in range(100):
                ready = run(["docker", "exec", work.name, "pg_isready", "-h", "127.0.0.1", "-U", "postgres"])
                if ready.returncode == 0:
                    break
                time.sleep(0.1)
            else:
                raise RuntimeError("Disposable PostgreSQL did not become ready")
            binding = run(["docker", "port", work.name, "5432/tcp"])
            if binding.returncode:
                raise RuntimeError(binding.stdout)
            port = binding.stdout.strip().rsplit(":", 1)[1]
            probe(work, port)
            if self_test:
                for mutation in mutations:
                    probe(work, port, mutation)
                probe(work, port, label="restored")
        except Exception:

            destination = Path(tempfile.mkdtemp(prefix="artex-formal-failure-")) / "evidence"
            shutil.copytree(work, destination)
            print(f"Failure evidence: {destination}", file=sys.stderr)
            raise
        finally:
            if container_attempted:
                found = run(["docker", "container", "ls", "--all", "--quiet",
                             "--filter", f"name=^/{work.name}$"])
                if found.returncode:
                    raise RuntimeError(f"Could not check owned container {work.name}: {found.stdout}")
                if found.stdout.strip():
                    removed = run(["docker", "rm", "--force", work.name])
                    if removed.returncode:
                        raise RuntimeError(f"Could not remove owned container {work.name}: {removed.stdout}")
    print("PASS: approval verification complete; product files unchanged", flush=True)


if __name__ == "__main__":
    main()
