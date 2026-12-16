"""SigmaMsg SDK for Python 3.8 or newer. One file, no dependencies.

    from sigmamsg import SigmaMsg

    sms = SigmaMsg(api_key=os.environ["SIGMAMSG_API_KEY"])
    sms.send("+971500000000", "Hello from SigmaMsg")
"""

import json
import random
import socket
import time
import urllib.error
import urllib.parse
import urllib.request
import uuid
from datetime import datetime
from typing import Any, Dict, List, Mapping, Optional, Union

__version__ = "1.0.0"
__all__ = [
    "SigmaMsg",
    "SigmaMsgError",
    "AuthenticationError",
    "ForbiddenError",
    "NotFoundError",
    "ConflictError",
    "ValidationError",
    "RateLimitError",
    "ConnectionError",
    "DEFAULT_BASE_URL",
]

DEFAULT_BASE_URL = "https://sms.cybersigmacs.com"

# Statuses which mean the request did not reach the API, or the API asks to try again.
_RETRY_STATUSES = {409, 502, 503, 504}


class SigmaMsgError(Exception):
    """The base class of every error the SDK raises."""

    def __init__(self, message: str, status: int = 0, data: Any = None, retry_after: Optional[int] = None):
        super().__init__(message)
        self.message = message
        #: The HTTP status code, or 0 when the API could not be reached.
        self.status = status
        #: The ``data`` field of the error response.
        self.data = data
        #: Seconds to wait before trying again, when the API says so.
        self.retry_after = retry_after


class AuthenticationError(SigmaMsgError):
    """401: the API key is missing or wrong."""


class ForbiddenError(SigmaMsgError):
    """403: the key is disabled, not allowed from this IP address, or cannot call this endpoint."""


class NotFoundError(SigmaMsgError):
    """404: the message, template or code does not exist."""


class ConflictError(SigmaMsgError):
    """409: a request with the same Idempotency-Key is still running."""


class ValidationError(SigmaMsgError):
    """422: a field is wrong. ``errors`` has the problems of each field."""

    @property
    def errors(self) -> Dict[str, List[str]]:
        return self.data if isinstance(self.data, dict) else {}


class RateLimitError(SigmaMsgError):
    """429: a limit was reached. Wait ``retry_after`` seconds."""


class ConnectionError(SigmaMsgError):  # noqa: A001 - the name matches the other SDKs
    """The API could not be reached or did not answer in time."""


_ERRORS = {
    401: AuthenticationError,
    403: ForbiddenError,
    404: NotFoundError,
    409: ConflictError,
    422: ValidationError,
    429: RateLimitError,
}


class SigmaMsg:
    """A client for the SigmaMsg API.

    :param api_key: The API key of your project. It starts with ``sk_``.
    :param base_url: The address of your SigmaMsg server.
    :param timeout: Seconds to wait for an answer.
    :param max_retries: How often a failed request is tried again when that is safe.
    """

    def __init__(
        self,
        api_key: str,
        base_url: str = DEFAULT_BASE_URL,
        timeout: float = 30.0,
        max_retries: int = 2,
    ):
        if not api_key:
            raise SigmaMsgError("An API key is required. Create one on the Projects page.")
        self.api_key = api_key
        self.base_url = (base_url or DEFAULT_BASE_URL).rstrip("/")
        self.timeout = timeout
        self.max_retries = max_retries

    # ------------------------------------------------------------------ messages

    def send(
        self,
        to: str,
        content: str,
        from_: Optional[str] = None,
        send_at: Optional[Union[datetime, str]] = None,
        request_id: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        attachments: Optional[List[str]] = None,
    ) -> Dict[str, Any]:
        """Send an SMS. SigmaMsg picks the phone unless ``from_`` is set."""
        body = {"to": to, "content": content}
        body.update(_message_fields(from_, send_at, request_id, attachments))
        return self._post("/v1/messages/send", body, idempotency_key)

    def send_template(
        self,
        to: str,
        template: str,
        variables: Optional[Mapping[str, Any]] = None,
        from_: Optional[str] = None,
        send_at: Optional[Union[datetime, str]] = None,
        request_id: Optional[str] = None,
        idempotency_key: Optional[str] = None,
    ) -> Dict[str, Any]:
        """Send an SMS made from a template, for example ``order-shipped``."""
        body = {"to": to, "template": template, "variables": _strings(variables)}
        body.update(_message_fields(from_, send_at, request_id, None))
        return self._post("/v1/messages/send", body, idempotency_key)

    def send_bulk(
        self,
        to: List[str],
        content: str,
        from_: Optional[str] = None,
        send_at: Optional[Union[datetime, str]] = None,
        request_id: Optional[str] = None,
        idempotency_key: Optional[str] = None,
    ) -> List[Dict[str, Any]]:
        """Send the same text to up to 1000 phone numbers."""
        body = {"to": list(to), "content": content}
        body.update(_message_fields(from_, send_at, request_id, None))
        return self._post("/v1/messages/bulk-send", body, idempotency_key)

    def send_bulk_template(
        self,
        to: List[str],
        template: str,
        variables: Optional[Mapping[str, Any]] = None,
        from_: Optional[str] = None,
        send_at: Optional[Union[datetime, str]] = None,
        request_id: Optional[str] = None,
        idempotency_key: Optional[str] = None,
    ) -> List[Dict[str, Any]]:
        """Send a template to up to 1000 phone numbers."""
        body = {"to": list(to), "template": template, "variables": _strings(variables)}
        body.update(_message_fields(from_, send_at, request_id, None))
        return self._post("/v1/messages/bulk-send", body, idempotency_key)

    def get_message(self, message_id: str) -> Dict[str, Any]:
        """Get a message and its status."""
        return self.request("GET", "/v1/messages/" + urllib.parse.quote(message_id, safe=""))

    # ------------------------------------------------------------------ OTP

    def send_otp(
        self,
        to: str,
        length: Optional[int] = None,
        expires_in: Optional[int] = None,
        max_attempts: Optional[int] = None,
        content: Optional[str] = None,
        template: Optional[str] = None,
        variables: Optional[Mapping[str, Any]] = None,
        from_: Optional[str] = None,
        idempotency_key: Optional[str] = None,
    ) -> Dict[str, Any]:
        """Send a one-time password. SigmaMsg creates the code and checks it with ``verify_otp``."""
        body: Dict[str, Any] = {"to": to}
        if from_:
            body["from"] = from_
        if content:
            body["content"] = content
        if template:
            body["template"] = template
        if variables:
            body["variables"] = _strings(variables)
        if length:
            body["length"] = length
        if expires_in:
            body["expires_in"] = expires_in
        if max_attempts:
            body["max_attempts"] = max_attempts
        return self._post("/v1/otp/send", body, idempotency_key)

    def verify_otp(self, to: Optional[str] = None, code: Optional[str] = None, otp_id: Optional[str] = None) -> Dict[str, Any]:
        """Check the code a user entered. The result has ``verified`` True when the code is correct.

        Pass the phone number and the code, or ``otp_id`` and the code.
        """
        body: Dict[str, Any] = {"code": "" if code is None else str(code)}
        if to:
            body["to"] = to
        if otp_id:
            body["id"] = otp_id
        # A verify request is not retried: every try counts as an attempt.
        return self.request("POST", "/v1/otp/verify", body=body, retry=False)

    # ------------------------------------------------------------------ other

    def templates(self) -> List[Dict[str, Any]]:
        """The templates of your account."""
        return self.request("GET", "/v1/templates")

    def project(self) -> Dict[str, Any]:
        """The project of the API key, with the phones it can send from: ``{"project": {...}, "phones": [...]}``."""
        return self.request("GET", "/v1/projects/current")

    def report(self, days: Optional[int] = None, owner: Optional[str] = None) -> Dict[str, Any]:
        """The number of sent, delivered and failed messages per day, project and phone."""
        query: Dict[str, Any] = {}
        if days:
            query["days"] = days
        if owner:
            query["owner"] = owner
        return self.request("GET", "/v1/reports", query=query)

    def request(
        self,
        method: str,
        path: str,
        body: Any = None,
        query: Optional[Mapping[str, Any]] = None,
        idempotency_key: Optional[str] = None,
        retry: Optional[bool] = None,
    ) -> Any:
        """Call any endpoint of the API. Returns the ``data`` field of the response."""
        url = self.base_url + path
        if query:
            url += "?" + urllib.parse.urlencode({key: str(value) for key, value in query.items()})

        headers = {
            "x-api-key": self.api_key,
            "Accept": "application/json",
            "User-Agent": "sigmamsg-python/" + __version__,
        }
        data = None
        if body is not None:
            headers["Content-Type"] = "application/json"
            data = json.dumps(body).encode("utf-8")
        if idempotency_key:
            headers["Idempotency-Key"] = idempotency_key

        # Only requests which cannot send a message twice are retried.
        can_retry = retry if retry is not None else (method == "GET" or bool(idempotency_key))
        attempts = self.max_retries + 1 if can_retry else 1
        last_error: Optional[SigmaMsgError] = None
        for attempt in range(attempts):
            if attempt > 0:
                time.sleep(_backoff(attempt, last_error.retry_after if last_error else None))
            try:
                return self._call(method, url, headers, data)
            except SigmaMsgError as error:
                last_error = error
                retryable = isinstance(error, ConnectionError) or error.status in _RETRY_STATUSES
                if not retryable or attempt == attempts - 1:
                    raise
        raise last_error  # pragma: no cover

    def _post(self, path: str, body: Dict[str, Any], idempotency_key: Optional[str]) -> Any:
        return self.request("POST", path, body=body, idempotency_key=idempotency_key or str(uuid.uuid4()))

    def _call(self, method: str, url: str, headers: Dict[str, str], data: Optional[bytes]) -> Any:
        req = urllib.request.Request(url, data=data, headers=headers, method=method)
        try:
            with urllib.request.urlopen(req, timeout=self.timeout) as response:
                return _data(_parse(response.read()))
        except urllib.error.HTTPError as error:
            try:
                payload = _parse(error.read())
            finally:
                error.close()
            message = payload.get("message") if isinstance(payload, dict) else None
            error_data = payload.get("data") if isinstance(payload, dict) else None
            retry_after = None
            if isinstance(error_data, dict) and isinstance(error_data.get("retry_after"), (int, float)):
                retry_after = int(error_data["retry_after"])
            elif error.headers.get("Retry-After", "").isdigit():
                retry_after = int(error.headers["Retry-After"])
            error_class = _ERRORS.get(error.code, SigmaMsgError)
            raise error_class(
                message or "SigmaMsg returned HTTP %d" % error.code,
                status=error.code,
                data=error_data,
                retry_after=retry_after,
            ) from None
        except (urllib.error.URLError, socket.timeout, TimeoutError, OSError) as error:
            reason = getattr(error, "reason", error)
            if isinstance(reason, (socket.timeout, TimeoutError)):
                message = "SigmaMsg did not answer within %s seconds" % self.timeout
            else:
                message = "Cannot reach SigmaMsg at %s: %s" % (self.base_url, reason)
            raise ConnectionError(message) from error


def _message_fields(from_, send_at, request_id, attachments) -> Dict[str, Any]:
    fields: Dict[str, Any] = {}
    if from_:
        fields["from"] = from_
    if request_id:
        fields["request_id"] = request_id
    if send_at:
        fields["send_at"] = send_at.isoformat() if isinstance(send_at, datetime) else send_at
    if attachments:
        fields["attachments"] = list(attachments)
    return fields


def _strings(variables: Optional[Mapping[str, Any]]) -> Dict[str, str]:
    return {str(key): str(value) for key, value in (variables or {}).items()}


def _parse(raw: bytes) -> Any:
    if not raw:
        return None
    try:
        return json.loads(raw.decode("utf-8"))
    except ValueError:
        return None


def _data(payload: Any) -> Any:
    if isinstance(payload, dict) and "data" in payload:
        return payload["data"]
    return payload


def _backoff(attempt: int, retry_after: Optional[int]) -> float:
    if retry_after and retry_after <= 10:
        return float(retry_after)
    return 0.5 * (2 ** (attempt - 1)) + random.random() / 4
