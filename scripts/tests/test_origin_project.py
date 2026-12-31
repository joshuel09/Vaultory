"""Exercise the real Make recipe without starting Docker services."""
import os
from pathlib import Path
import subprocess
import tempfile
import unittest


class OriginProjectIsolation(unittest.TestCase):
    def test_concurrent_invocations_use_distinct_projects_and_consistent_cleanup(self):
        repo = Path(__file__).resolve().parents[2]
        with tempfile.TemporaryDirectory(prefix="origin-recipe-") as temporary:
            root = Path(temporary)
            stub = root / "compose"
            stub.write_text('#!/bin/sh\nprintf "%s\\n" "$*" >> "$ORIGIN_CAPTURE"\n')
            stub.chmod(0o755)
            processes = []
            for index in range(2):
                env = os.environ.copy()
                env.update(COMPOSE_PROJECT_NAME=f"checkout-{index}", ORIGIN_CAPTURE=str(root / str(index)))
                processes.append(subprocess.Popen(
                    ["make", "--no-print-directory", "test-origin-proxy", f"COMPOSE={stub}"],
                    cwd=repo, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                ))
            for process in processes:
                process.communicate(timeout=20)
                self.assertEqual(process.returncode, 0, "Make recipe failed")
            projects = []
            for index in range(2):
                calls = [line.split() for line in (root / str(index)).read_text().splitlines()]
                self.assertEqual(len(calls), 3, "Expected start, test and cleanup")
                selected = [call[call.index("-p") + 1] for call in calls]
                self.assertEqual(len(set(selected)), 1, "Cleanup selected a different project")
                self.assertTrue(selected[0].startswith("vaultory-origin-test-"))
                self.assertIn("up", calls[0])
                self.assertIn("run", calls[1])
                self.assertIn("down", calls[2])
                projects.append(selected[0])
            self.assertNotEqual(*projects, "Concurrent invocations share a database")
