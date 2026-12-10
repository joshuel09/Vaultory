"""Safety and negative controls for the opt-in log canary check."""
import importlib.util
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location('log_privacy', Path(__file__).parents[1] / 'check-log-privacy.py')
probe = importlib.util.module_from_spec(spec)
spec.loader.exec_module(probe)


class LogPrivacyTests(unittest.TestCase):
    def test_refuses_shared_projects_and_remote_or_credentialed_origins(self):
        for project, url in [
            ('vaultory', 'http://localhost:3000'),
            ('vaultory-local-preview', 'http://localhost:3000'),
            ('vaultory-log-canary-test', 'https://example.test:3000'),
            ('vaultory-log-canary-test', 'http://user:password@localhost:3000'),
            ('vaultory-log-canary-test', 'http://localhost:3000/private'),
        ]:
            with self.subTest(project=project, url=url), self.assertRaises(probe.CheckFailed):
                probe.check_target(project, url)
        self.assertEqual(probe.check_target('vaultory-log-canary-test', 'http://localhost:49184'), 49184)

    def test_detects_raw_and_encoded_values_without_returning_them(self):
        canaries = {'email': ['private@example.test'], 'reset-token': ['secret/token']}
        self.assertEqual(probe.leaked_categories('private@example.test secret%2Ftoken', canaries),
                         ['email', 'reset-token'])
        self.assertEqual(probe.leaked_categories('{"event":"auth","status":200}', canaries), [])


if __name__ == '__main__':
    unittest.main()
