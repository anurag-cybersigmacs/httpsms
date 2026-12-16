# SigmaMsg for Python

One file, no dependencies, Python 3.8 or newer. Download
[sigmamsg.py](https://sms.cybersigmacs.com/sdks/python/sigmamsg.py) next to your code, or install this folder with
`pip install ./python`.

```python
import os
from sigmamsg import SigmaMsg, RateLimitError

sms = SigmaMsg(os.environ["SIGMAMSG_API_KEY"], base_url="https://sms.cybersigmacs.com")

sms.send("+971500000000", "Your order is on the way")
sms.send("+971500000000", "Your order is on the way", idempotency_key="order-1042-shipped")
sms.send_template("+971500000000", "order-shipped", {"name": "Sara", "order": "1042"})
sms.send_bulk(["+971500000000", "+971500000001"], "We are open on Friday")

otp = sms.send_otp("+971500000000", length=6, expires_in=300)
if sms.verify_otp("+971500000000", "123456")["verified"]:
    pass  # log the user in

try:
    sms.send("+971500000000", "Hi")
except RateLimitError as error:
    print(f"try again in {error.retry_after} seconds")
```

Django and Flask need nothing special: make one client at start-up and use it everywhere.
See https://sms.cybersigmacs.com/docs for every field.
