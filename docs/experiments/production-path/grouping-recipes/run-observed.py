#!/usr/bin/env python3
"""Run the unchanged public harness, retrying only evidenced external overlaps."""
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import re
import runpy
import signal
import subprocess
import sys
import time

BUSY = {'go', 'compile', 'link', 'asm', 'clang', 'rustc', 'cargo', 'docker-buildx'}
INTERVAL = 1.0
DRIVER = Path(__file__).resolve()
ORIGINAL_SPEC = importlib.util.spec_from_file_location


CPU_OBSERVATIONS = []

def external_processes(child=None):
    lines = subprocess.check_output(['ps', '-axo', 'pid=,ppid=,pcpu=,comm='], text=True)
    rows = [line.split(None, 3) for line in lines.splitlines()]
    rows = [row for row in rows if len(row) == 4]
    own = {os.getpid()}
    if child is not None:
        own.add(child)
    while True:
        expanded = own | {int(pid) for pid, parent, _, _ in rows if int(parent) in own}
        if expanded == own:
            break
        own = expanded
    others = [(int(pid), float(cpu), command) for pid, _, cpu, command in rows if int(pid) not in own]
    CPU_OBSERVATIONS.append({'time': time.time(), 'external_cpu_percent': sum(cpu for _, cpu, _ in others),
                             'top': [{'pid': pid, 'cpu_percent': cpu, 'command': command}
                                     for pid, cpu, command in sorted(others, key=lambda x: -x[1])[:5]]})
    busy = [{'pid': pid, 'cpu_percent': cpu, 'command': command}
            for pid, cpu, command in others
            if Path(command).name in BUSY or command.endswith('.test')]
    docker = [pid for pid, _, command in others if Path(command).name in {'docker-compose', 'docker'}]
    for pid in docker:
        args = subprocess.run(['ps', '-p', str(pid), '-o', 'args='], capture_output=True, text=True).stdout
        if re.search(r'\b(exec|run|build|bake)\b', args):
            busy.append({'pid': pid, 'command': 'Docker exec/run/build workload; command arguments omitted.'})
    return busy



def wait_idle():
    announced = False
    while True:
        busy = external_processes()
        if not busy:
            time.sleep(INTERVAL)
            if not external_processes():
                return
        elif not announced:
            print('Waiting for external builds/tests:', json.dumps(busy), flush=True)
            announced = True
        time.sleep(INTERVAL)


def install(module):
    def run(command, target, env):
        if target.exists():
            raise RuntimeError('Refusing to overwrite ' + str(target))
        attempts = []
        while True:
            CPU_OBSERVATIONS.clear()
            wait_idle()
            CPU_OBSERVATIONS.clear()
            started, load_start = time.time(), os.getloadavg()
            with target.open('w') as stream:
                process = subprocess.Popen(command, cwd=module.REPO, env=env,
                                           stdout=stream, stderr=subprocess.STDOUT,
                                           start_new_session=True)
                overlap = []
                while True:
                    try:
                        process.wait(timeout=INTERVAL)
                        overlap = external_processes()
                        break
                    except subprocess.TimeoutExpired:
                        overlap = external_processes(process.pid)
                        if overlap:
                            try:
                                os.killpg(process.pid, signal.SIGTERM)
                            except ProcessLookupError:
                                pass
                            process.wait()
                            break
            elapsed = time.time() - started
            if overlap:
                rejected = target.with_name(target.stem + '.interrupted-' + str(len(attempts)) + target.suffix)
                target.rename(rejected)
                record = {'command': command, 'output': rejected.name, 'started': started,
                          'seconds': elapsed, 'external_processes': overlap,
                          'reason': 'External build/test overlap; excluded without inspecting benchmark results.',
                          'host_cpu_observations': list(CPU_OBSERVATIONS)}
                attempts.append(record)
                target.with_suffix('.interruptions.json').write_text(json.dumps(attempts, indent=2) + '\n')
                print('Excluded external overlap:', rejected.name, flush=True)
                continue
            if process.returncode:
                raise subprocess.CalledProcessError(process.returncode, command)
            if any(arg.startswith('-test.bench=') for arg in command):
                if re.search(r'^Benchmark\S+\s+\d+\s+[\d.]+\s+ns/op', target.read_text(), re.MULTILINE) is None:
                    raise RuntimeError('No benchmark samples: ' + str(target))
            return {'command': command, 'output': target.name, 'started': started,
                    'seconds': elapsed, 'loadavg_start': load_start, 'loadavg_end': os.getloadavg(),
                    'external_monitor_interval_seconds': INTERVAL,
                    'host_cpu_policy': 'Build/test isolation; ordinary OS background activity recorded without an arbitrary CPU cutoff.',
                    'host_cpu_observations': list(CPU_OBSERVATIONS),
                    'serialization_driver_sha256': hashlib.sha256(DRIVER.read_bytes()).hexdigest(),
                    'excluded_attempts': attempts}
    module.run = run


def patched_spec(name, *args, **kwargs):
    spec = ORIGINAL_SPEC(name, *args, **kwargs)
    if name == 'public_runner':
        original_exec = spec.loader.exec_module
        def execute(module):
            original_exec(module)
            install(module)
        spec.loader.exec_module = execute
    return spec


# Do not let task scripts such as inspect.py shadow Python standard modules.
sys.path = [p for p in sys.path if Path(p or '.').resolve() != DRIVER.parent]
importlib.util.spec_from_file_location = patched_spec
sys.argv[0] = 'docs/experiments/dispatch-candidates/run.py'
runpy.run_path(sys.argv[0], run_name='__main__')
