#!/usr/bin/env python3
"""Exercise private canaries against an explicitly disposable running Compose stack."""
import argparse
import datetime
import http.cookiejar
import json
from pathlib import Path
import re
import signal
import struct
import subprocess
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
import uuid
import zlib


class CheckFailed(Exception):
    """Only static, non-content diagnostics may be reported to the terminal."""


def check_target(project, url):
    parsed = urllib.parse.urlsplit(url)
    if (not re.fullmatch(r'vaultory-log-canary-[a-z0-9-]+', project)
            or parsed.scheme != 'http' or parsed.hostname not in ('localhost', '127.0.0.1')
            or not parsed.port or parsed.username or parsed.password
            or parsed.path not in ('', '/') or parsed.query or parsed.fragment):
        raise CheckFailed('Use a disposable vaultory-log-canary-* project and plain loopback origins')
    return parsed.port


def leaked_categories(logs, canaries):
    return sorted(category for category, values in canaries.items()
                  if any(value and (value in logs or urllib.parse.quote(value, safe='') in logs)
                         for value in values))


def png(marker):
    def chunk(kind, data):
        return struct.pack('!I', len(data)) + kind + data + struct.pack('!I', zlib.crc32(kind + data))
    return (b'\x89PNG\r\n\x1a\n'
            + chunk(b'IHDR', struct.pack('!2I5B', 1, 1, 8, 2, 0, 0, 0))
            + chunk(b'tEXt', b'Description\x00' + marker.encode())
            + chunk(b'IDAT', zlib.compress(b'\x00\x44\x66\x88')) + chunk(b'IEND', b''))


def run(args):
    port = check_target(args.project, args.url)
    mail_port = check_target(args.project, args.mailpit)
    deadline = time.monotonic() + 240
    compose = ['docker', 'compose', '-f', str(Path(args.compose_file).resolve()),
               '-p', args.project, '--profile', 'dev']

    def remaining():
        left = deadline - time.monotonic()
        if left <= 0:
            raise CheckFailed('Canary check exceeded its four-minute budget')
        return min(left, 30)

    def docker(*command):
        result = subprocess.run(compose + list(command), capture_output=True, text=True,
                                timeout=remaining())
        if result.returncode:
            raise CheckFailed('Compose command failed; captured output withheld for privacy')
        return result.stdout

    for service, container_port, expected in [('frontend', '3000', port), ('mailpit', '8025', mail_port)]:
        published = docker('port', service, container_port).splitlines()
        if not published or not all(line.endswith(':' + str(expected)) for line in published):
            raise CheckFailed('Origin does not match the disposable project published port')

    origin = args.url.rstrip('/')
    mailpit = args.mailpit.rstrip('/')
    jar = http.cookiejar.CookieJar()
    client = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))
    since = datetime.datetime.now(datetime.timezone.utc).isoformat()
    marker = 'privacy-canary-' + uuid.uuid4().hex
    email, password, new_password = marker + '@example.test', marker + '-old', marker + '-new'
    canaries = {'email': [email], 'password': [password, new_password],
                'private-content': [marker], 'reset-token': [], 'session': []}

    phase = 'initialization'

    def request(path, payload=None, expected=200, raw=None, content_type=None, base=origin):
        data = json.dumps(payload).encode() if payload is not None else raw
        headers = {'Origin': origin}
        if data is not None:
            headers['Content-Type'] = content_type or 'application/json'
        req = urllib.request.Request(base + path, data=data, headers=headers)
        try:
            response = client.open(req, timeout=remaining())
        except urllib.error.HTTPError as error:
            response = error
        with response:
            status, final_url = response.status, response.geturl()
            body = response.read(2 * 1024 * 1024 + 1)
        if status != expected:
            raise CheckFailed(phase + ' returned HTTP ' + str(status) + ' instead of ' + str(expected))
        if len(body) > 2 * 1024 * 1024:
            raise CheckFailed('Canary response exceeded its size bound')
        canaries['session'].extend(value for cookie in jar
                                   for value in (cookie.value, urllib.parse.unquote(cookie.value)))
        return body, final_url

    def post(path, payload, expected=200):
        body, _ = request(path, payload, expected)
        return json.loads(body)

    phase = 'sign-up'
    post('/api/auth/sign-up/email', {'email': email, 'password': password, 'name': marker})
    post('/api/auth/sign-out', {})
    post('/api/auth/sign-in/email', {'email': email, 'password': marker + '-wrong'}, 401)
    canaries['password'].append(marker + '-wrong')
    post('/api/auth/sign-in/email', {'email': email, 'password': password})
    phase = 'upload and private save'
    boundary = 'canary-' + uuid.uuid4().hex
    data = (f'--{boundary}\r\nContent-Disposition: form-data; name="file"; '
            f'filename="{marker}.png"\r\nContent-Type: image/png\r\n\r\n').encode()
    data += png(marker) + f'\r\n--{boundary}--\r\n'.encode()
    uploaded, _ = request('/api/images', expected=201, raw=data,
                          content_type='multipart/form-data; boundary=' + boundary)
    image_id = json.loads(uploaded)['id']
    collectible = post('/api/collectibles', {'submissionKey': uuid.uuid4().hex,
                       'name': marker, 'notes': marker, 'collectionStatus': 'owned',
                       'imageId': image_id}, 201)
    if collectible.get('name') != marker:
        raise CheckFailed('Private collectible content was not persisted')
    phase = 'request reset and read mail'
    post('/api/auth/request-password-reset', {'email': email, 'redirectTo': '/reset-password'})
    text = None
    for _ in range(20):
        result, _ = request('/api/v1/search?query=' + urllib.parse.quote('to:' + email), base=mailpit)
        for message in json.loads(result).get('messages', []):
            detail, _ = request('/api/v1/message/' + message['ID'], base=mailpit)
            candidate = json.loads(detail).get('Text', '')
            if '/reset-password/' in candidate:
                text = candidate
                break
        if text:
            break
        time.sleep(min(0.25, remaining()))
    if not text:
        raise CheckFailed('Reset mail did not arrive within the bounded poll')
    link = re.search(r'https?://\S+', text)
    if not link or urllib.parse.urlsplit(link[0]).netloc != urllib.parse.urlsplit(origin).netloc:
        raise CheckFailed('Reset link does not match the disposable frontend origin')
    token = urllib.parse.urlsplit(link[0]).path.rsplit('/', 1)[-1]
    canaries['reset-token'].append(token)
    # Follow the real credential-bearing link, including its redirect through Next.js.
    phase = 'follow reset link'
    _, destination = request(link[0][len(origin):])
    if urllib.parse.parse_qs(urllib.parse.urlsplit(destination).query).get('token') != [token]:
        raise CheckFailed('Reset link did not reach the expected token form')
    phase = 'replace password'
    post('/api/auth/reset-password', {'token': token, 'newPassword': new_password})
    post('/api/auth/sign-out', {})
    post('/api/auth/sign-in/email', {'email': email, 'password': password}, 401)
    post('/api/auth/sign-in/email', {'email': email, 'password': new_password})
    phase = 'capture logs'
    # Capture services separately so a silent/missing logger cannot produce a false pass.
    for service, signal in [('frontend', '"event":"auth"'), ('backend', '"msg":"request"')]:
        logs = docker('logs', '--since', since, '--no-color', '--no-log-prefix', service)
        if signal not in logs:
            raise CheckFailed('Expected operational log signal missing for ' + service)
        categories = leaked_categories(logs, canaries)
        if categories:
            raise CheckFailed(service + ' log leaked categories: ' + ', '.join(categories))
    print('PASS: sign-up, refused/accepted sign-in, image upload, private collectible save, '
          'reset link and password replacement; no canaries in backend/frontend operational logs')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--project', required=True)
    parser.add_argument('--url', required=True)
    parser.add_argument('--mailpit', required=True)
    parser.add_argument('--compose-file', default=str(Path(__file__).resolve().parents[1] / 'compose.yaml'))
    args = parser.parse_args()
    def expired(_signum, _frame):
        raise CheckFailed('Canary check exceeded its four-minute deadline')

    # This Docker development check runs on Unix hosts (macOS/Linux).
    signal.signal(signal.SIGALRM, expired)
    signal.alarm(240)
    try:
        run(args)
    except Exception as error:
        # Dependency exceptions may quote a request URL or response. Never serialize them.
        print(str(error) if isinstance(error, CheckFailed) else 'Canary check failed (' + type(error).__name__ + '); raw diagnostic withheld',
              file=sys.stderr)
        return 1
    finally:
        signal.alarm(0)
    return 0


if __name__ == '__main__':
    sys.exit(main())
