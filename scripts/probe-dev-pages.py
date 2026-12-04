#!/usr/bin/env python3
"""Bounded unauthenticated time-to-response-headers probe; not a browser benchmark."""
import argparse
import json
import time
import urllib.error
import urllib.request

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--url', default='http://localhost:3000')
args = parser.parse_args()
deadline = time.monotonic() + 60
results = []
failed = False
for cycle in range(1, 3):
    for route in ('/', '/sign-in', '/register', '/forgot-password'):
        remaining = deadline - time.monotonic()
        if remaining <= 0:
            failed = True
            break
        started = time.monotonic()
        try:
            # Closing after headers avoids an unbounded body download. No cookies or credentials.
            with urllib.request.urlopen(args.url.rstrip('/') + route,
                                        timeout=min(10, remaining)) as response:
                status = response.status
        except urllib.error.HTTPError as error:
            status = error.code
            error.close()
        except (urllib.error.URLError, TimeoutError, OSError) as error:
            status = type(error).__name__
        failed |= status != 200
        results.append({'cycle': cycle, 'route': route, 'status': status,
                        'header_seconds': round(time.monotonic() - started, 3)})
    if time.monotonic() >= deadline:
        break
print(json.dumps({'measurement': 'response_headers_only', 'results': results}, indent=2))
raise SystemExit(1 if failed or len(results) != 8 else 0)
