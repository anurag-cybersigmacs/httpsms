import json
import os
import sys
import threading
import unittest
from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

import sigmamsg  # noqa: E402
from sigmamsg import (  # noqa: E402
    AuthenticationError,
    ConnectionError,
    ForbiddenError,
    RateLimitError,
    SigmaMsg,
    SigmaMsgError,
    ValidationError,
)


class FakeAPI:
    """A fake SigmaMsg API. Each test sets ``respond`` and reads ``requests``."""

    def __init__(self):
        self.requests = []
        self.respond = lambda request, count: (200, {}, {"status": "success", "data": {"id": "m1"}})
        api = self

        class Handler(BaseHTTPRequestHandler):
            def _handle(self):
                length = int(self.headers.get("Content-Length") or 0)
                raw = self.rfile.read(length) if length else b""
                request = {
                    "method": self.command,
                    "path": self.path,
                    "headers": {key.lower(): value for key, value in self.headers.items()},
                    "body": json.loads(raw) if raw else None,
                }
                api.requests.append(request)
                status, headers, body = api.respond(request, len(api.requests))
                payload = json.dumps(body).encode()
                self.send_response(status)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(payload)))
                for key, value in headers.items():
                    self.send_header(key, value)
                self.end_headers()
                self.wfile.write(payload)

            do_GET = _handle
            do_POST = _handle

            def log_message(self, *args):
                pass

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.url = "http://127.0.0.1:%d" % self.server.server_address[1]
        threading.Thread(target=self.server.serve_forever, daemon=True).start()

    def close(self):
        self.server.shutdown()
        self.server.server_close()


class SigmaMsgTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.api = FakeAPI()
        sigmamsg._backoff = lambda attempt, retry_after: 0.01

    @classmethod
    def tearDownClass(cls):
        cls.api.close()

    def setUp(self):
        self.api.requests = []
        self.api.respond = lambda request, count: (200, {}, {"status": "success", "data": {"id": "m1"}})
        self.sms = SigmaMsg(api_key="sk_test", base_url=self.api.url + "/")

    def test_send(self):
        message = self.sms.send("+971500000000", "Hello")
        self.assertEqual(message, {"id": "m1"})
        request = self.api.requests[0]
        self.assertEqual(request["method"], "POST")
        self.assertEqual(request["path"], "/v1/messages/send")
        self.assertEqual(request["headers"]["x-api-key"], "sk_test")
        self.assertEqual(len(request["headers"]["idempotency-key"]), 36)
        self.assertTrue(request["headers"]["user-agent"].startswith("sigmamsg-python/"))
        self.assertEqual(request["body"], {"to": "+971500000000", "content": "Hello"})

    def test_send_options(self):
        self.sms.send(
            "+971500000000",
            "Hello",
            from_="+971501110000",
            send_at=datetime(2026, 1, 1, 9, 0, tzinfo=timezone.utc),
            request_id="order-1",
            idempotency_key="order-1-shipped",
        )
        request = self.api.requests[0]
        self.assertEqual(request["headers"]["idempotency-key"], "order-1-shipped")
        self.assertEqual(
            request["body"],
            {
                "to": "+971500000000",
                "content": "Hello",
                "from": "+971501110000",
                "request_id": "order-1",
                "send_at": "2026-01-01T09:00:00+00:00",
            },
        )

    def test_api_key_is_required(self):
        with self.assertRaises(SigmaMsgError):
            SigmaMsg(api_key="")

    def test_templates_and_bulk(self):
        self.sms.send_template("+971500000000", "order-shipped", {"name": "Asha", "total": 42})
        self.sms.send_bulk(["+971500000000", "+971500000001"], "Hi")
        self.sms.send_bulk_template(["+971500000000"], "promo", {"code": "X"})
        bodies = [request["body"] for request in self.api.requests]
        self.assertEqual(bodies[0], {"to": "+971500000000", "template": "order-shipped", "variables": {"name": "Asha", "total": "42"}})
        self.assertEqual(self.api.requests[1]["path"], "/v1/messages/bulk-send")
        self.assertEqual(bodies[1], {"to": ["+971500000000", "+971500000001"], "content": "Hi"})
        self.assertEqual(bodies[2], {"to": ["+971500000000"], "template": "promo", "variables": {"code": "X"}})

    def test_otp(self):
        self.sms.send_otp("+971500000000", length=4, expires_in=120, max_attempts=3, template="login-code")
        self.api.respond = lambda request, count: (200, {}, {"status": "success", "data": {"verified": True}})
        result = self.sms.verify_otp("+971500000000", "123456")
        self.sms.verify_otp(code=123456, otp_id="otp-1")
        self.assertTrue(result["verified"])
        send, verify, by_id = self.api.requests
        self.assertEqual(send["path"], "/v1/otp/send")
        self.assertEqual(send["body"], {"to": "+971500000000", "template": "login-code", "length": 4, "expires_in": 120, "max_attempts": 3})
        self.assertEqual(verify["body"], {"to": "+971500000000", "code": "123456"})
        self.assertNotIn("idempotency-key", verify["headers"])
        self.assertEqual(by_id["body"], {"id": "otp-1", "code": "123456"})

    def test_gets(self):
        self.sms.get_message("a b")
        self.sms.project()
        self.sms.templates()
        self.sms.report(days=7, owner="+971501110000")
        self.assertEqual(
            [request["method"] + " " + request["path"] for request in self.api.requests],
            [
                "GET /v1/messages/a%20b",
                "GET /v1/projects/current",
                "GET /v1/templates",
                "GET /v1/reports?days=7&owner=%2B971501110000",
            ],
        )

    def test_errors(self):
        for status, error_class in ((401, AuthenticationError), (403, ForbiddenError), (422, ValidationError)):
            self.api.respond = lambda request, count, status=status: (
                status,
                {},
                {"status": "error", "message": "failed %d" % status, "data": {"to": ["wrong"]}},
            )
            with self.assertRaises(error_class) as context:
                self.sms.send("+971500000000", "Hi")
            self.assertEqual(context.exception.status, status)
            self.assertEqual(context.exception.message, "failed %d" % status)
        self.assertEqual(context.exception.errors, {"to": ["wrong"]})

    def test_rate_limit_is_not_retried(self):
        self.api.respond = lambda request, count: (
            429,
            {"Retry-After": "18"},
            {"status": "error", "message": "too many", "data": {"retry_after": 18}},
        )
        with self.assertRaises(RateLimitError) as context:
            self.sms.send("+971500000000", "Hi")
        self.assertEqual(context.exception.retry_after, 18)
        self.assertEqual(len(self.api.requests), 1)

    def test_retry_keeps_the_idempotency_key(self):
        self.api.respond = lambda request, count: (
            (503, {}, {"status": "error", "message": "unavailable"})
            if count == 1
            else (200, {}, {"status": "success", "data": {"id": "m2"}})
        )
        message = self.sms.send("+971500000000", "Hi")
        self.assertEqual(message["id"], "m2")
        first, second = self.api.requests
        self.assertEqual(first["headers"]["idempotency-key"], second["headers"]["idempotency-key"])

    def test_conflict_is_retried(self):
        self.api.respond = lambda request, count: (
            (409, {}, {"status": "error", "message": "still running"})
            if count < 3
            else (200, {}, {"status": "success", "data": {"id": "m3"}})
        )
        self.assertEqual(self.sms.send("+971500000000", "Hi")["id"], "m3")
        self.assertEqual(len(self.api.requests), 3)

    def test_verify_is_never_retried(self):
        self.api.respond = lambda request, count: (503, {}, {"status": "error", "message": "unavailable"})
        with self.assertRaises(SigmaMsgError):
            self.sms.verify_otp("+971500000000", "123456")
        self.assertEqual(len(self.api.requests), 1)

    def test_connection_error(self):
        sms = SigmaMsg(api_key="sk_test", base_url="http://127.0.0.1:1", max_retries=0)
        with self.assertRaises(ConnectionError):
            sms.send("+971500000000", "Hi")


if __name__ == "__main__":
    unittest.main()
