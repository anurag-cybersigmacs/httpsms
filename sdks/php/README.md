# SigmaMsg for PHP and Laravel

PHP 8.1 or newer with the curl extension. No dependencies.

## Plain PHP

Download [sigmamsg.php](https://sms.cybersigmacs.com/sdks/php/sigmamsg.php) and require it.

```php
require __DIR__ . '/sigmamsg.php';

$sms = new SigmaMsg\Client(getenv('SIGMAMSG_API_KEY'), 'https://sms.cybersigmacs.com');

$sms->send('+971500000000', 'Your order is on the way');
$sms->send('+971500000000', 'Your order is on the way', ['idempotency_key' => 'order-1042-shipped']);
$sms->sendTemplate('+971500000000', 'order-shipped', ['name' => 'Sara', 'order' => '1042']);
$sms->sendBulk(['+971500000000', '+971500000001'], 'We are open on Friday');

$otp = $sms->sendOtp('+971500000000', ['length' => 6, 'expires_in' => 300]);
if ($sms->verifyOtp('+971500000000', $_POST['code'])['verified']) {
    // log the user in
}

try {
    $sms->send('+971500000000', 'Hi');
} catch (SigmaMsg\RateLimitException $e) {
    echo "try again in {$e->retryAfter} seconds";
}
```

## Laravel

The same `sigmamsg.php` holds the `SigmaMsg` facade and its service provider. Pick one way to add it:

- **As a package.** Copy this folder into your project, for example to `packages/sigmamsg`, add it to
  `composer.json` and run `composer update cybersigmacs/sigmamsg`. Laravel finds the provider and the facade on
  its own.

  ```json
  "repositories": [{ "type": "path", "url": "packages/sigmamsg" }],
  "require": { "cybersigmacs/sigmamsg": "*" }
  ```

- **As one file.** Save `sigmamsg.php` as `app/Support/sigmamsg.php`, add `"app/Support/sigmamsg.php"` to
  `autoload.classmap` in `composer.json`, run `composer dump-autoload` and add
  `SigmaMsg\Laravel\SigmaMsgServiceProvider::class` to `bootstrap/providers.php` (Laravel 11 and newer) or to
  `providers` in `config/app.php`.

Then add the key to `.env`:

```dotenv
SIGMAMSG_API_KEY=sk_...
SIGMAMSG_BASE_URL=https://sms.cybersigmacs.com
```

```php
use SigmaMsg\Laravel\Facades\SigmaMsg;

SigmaMsg::send($order->phone, "Order {$order->id} is on the way");
```

You can also type-hint `SigmaMsg\Client` in a controller or a job. `SIGMAMSG_TIMEOUT` (seconds, 30) and
`SIGMAMSG_MAX_RETRIES` (2) change the timeout and the retries; a `config/sigmamsg.php` with the keys `api_key`,
`base_url`, `timeout` and `max_retries` overrides them. `php artisan config:cache` keeps working.
See https://sms.cybersigmacs.com/docs for every field.
