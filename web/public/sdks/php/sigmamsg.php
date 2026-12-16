<?php

/**
 * SigmaMsg SDK for PHP 8.1 or newer with the curl extension. One file, no dependencies.
 *
 *     require 'sigmamsg.php';
 *     $sms = new SigmaMsg\Client(getenv('SIGMAMSG_API_KEY'));
 *     $sms->send('+971500000000', 'Hello from SigmaMsg');
 *
 * In Laravel the same file also gives the SigmaMsg facade and its service provider. They are declared only when
 * Laravel is loaded, so the file works without it too.
 */

declare(strict_types=1);

namespace SigmaMsg {

/** The base class of every error the SDK throws. */
class SigmaMsgException extends \RuntimeException
{
    /**
     * @param int $status The HTTP status code, or 0 when the API could not be reached.
     * @param mixed $data The data field of the error response.
     * @param int|null $retryAfter Seconds to wait before trying again, when the API says so.
     */
    public function __construct(
        string $message,
        public readonly int $status = 0,
        public readonly mixed $data = null,
        public readonly ?int $retryAfter = null,
        ?\Throwable $previous = null,
    ) {
        parent::__construct($message, $status, $previous);
    }
}

/** 401: the API key is missing or wrong. */
class AuthenticationException extends SigmaMsgException
{
}

/** 403: the key is disabled, not allowed from this IP address, or cannot call this endpoint. */
class ForbiddenException extends SigmaMsgException
{
}

/** 404: the message, template or code does not exist. */
class NotFoundException extends SigmaMsgException
{
}

/** 409: a request with the same Idempotency-Key is still running. */
class ConflictException extends SigmaMsgException
{
}

/** 422: a field is wrong. errors() has the problems of each field. */
class ValidationException extends SigmaMsgException
{
    /** @return array<string, string[]> */
    public function errors(): array
    {
        return is_array($this->data) ? $this->data : [];
    }
}

/** 429: a limit was reached. Wait $retryAfter seconds. */
class RateLimitException extends SigmaMsgException
{
}

/** The API could not be reached or did not answer in time. */
class ConnectionException extends SigmaMsgException
{
}

/** A client for the SigmaMsg API. */
class Client
{
    public const VERSION = '1.0.0';
    public const DEFAULT_BASE_URL = 'https://sms.cybersigmacs.com';

    /** Statuses which mean the request did not reach the API, or the API asks to try again. */
    private const RETRY_STATUSES = [409, 502, 503, 504];

    private const ERRORS = [
        401 => AuthenticationException::class,
        403 => ForbiddenException::class,
        404 => NotFoundException::class,
        409 => ConflictException::class,
        422 => ValidationException::class,
        429 => RateLimitException::class,
    ];

    private string $baseUrl;

    /**
     * @param string $apiKey The API key of your project. It starts with sk_.
     * @param string|null $baseUrl The address of your SigmaMsg server.
     * @param int $timeout Seconds to wait for an answer.
     * @param int $maxRetries How often a failed request is tried again when that is safe.
     */
    public function __construct(
        private string $apiKey,
        ?string $baseUrl = null,
        private int $timeout = 30,
        private int $maxRetries = 2,
    ) {
        if ($apiKey === '') {
            throw new SigmaMsgException('An API key is required. Create one on the Projects page.');
        }
        if (!function_exists('curl_init')) {
            throw new SigmaMsgException('The SigmaMsg SDK needs the PHP curl extension.');
        }
        $this->baseUrl = rtrim($baseUrl ?: self::DEFAULT_BASE_URL, '/');
    }

    /**
     * Send an SMS. SigmaMsg picks the phone unless the "from" option is set.
     *
     * @param array{from?: string, send_at?: string|\DateTimeInterface, request_id?: string, idempotency_key?: string, attachments?: string[]} $options
     * @return array<string, mixed> The message.
     */
    public function send(string $to, string $content, array $options = []): array
    {
        $body = ['to' => $to, 'content' => $content] + $this->messageFields($options);
        return $this->post('/v1/messages/send', $body, $options);
    }

    /**
     * Send an SMS made from a template, for example order-shipped.
     *
     * @param array<string, scalar> $variables
     * @param array{from?: string, send_at?: string|\DateTimeInterface, request_id?: string, idempotency_key?: string} $options
     * @return array<string, mixed>
     */
    public function sendTemplate(string $to, string $template, array $variables = [], array $options = []): array
    {
        $body = ['to' => $to, 'template' => $template, 'variables' => $this->strings($variables)]
            + $this->messageFields($options);
        return $this->post('/v1/messages/send', $body, $options);
    }

    /**
     * Send the same text to up to 1000 phone numbers.
     *
     * @param string[] $to
     * @return array<int, array<string, mixed>> The messages.
     */
    public function sendBulk(array $to, string $content, array $options = []): array
    {
        $body = ['to' => array_values($to), 'content' => $content] + $this->messageFields($options);
        return $this->post('/v1/messages/bulk-send', $body, $options);
    }

    /**
     * Send a template to up to 1000 phone numbers.
     *
     * @param string[] $to
     * @param array<string, scalar> $variables
     * @return array<int, array<string, mixed>>
     */
    public function sendBulkTemplate(array $to, string $template, array $variables = [], array $options = []): array
    {
        $body = ['to' => array_values($to), 'template' => $template, 'variables' => $this->strings($variables)]
            + $this->messageFields($options);
        return $this->post('/v1/messages/bulk-send', $body, $options);
    }

    /**
     * Send a one-time password. SigmaMsg creates the code and checks it with verifyOtp().
     *
     * @param array{from?: string, content?: string, template?: string, variables?: array<string, scalar>, length?: int, expires_in?: int, max_attempts?: int, idempotency_key?: string} $options
     * @return array{id: string, to: string, expires_at: string, message: array<string, mixed>}
     */
    public function sendOtp(string $to, array $options = []): array
    {
        $body = ['to' => $to];
        foreach (['from', 'content', 'template', 'length', 'expires_in', 'max_attempts'] as $field) {
            if (isset($options[$field]) && $options[$field] !== '') {
                $body[$field] = $options[$field];
            }
        }
        if (!empty($options['variables'])) {
            $body['variables'] = $this->strings($options['variables']);
        }
        return $this->post('/v1/otp/send', $body, $options);
    }

    /**
     * Check the code a user entered. The result has verified=true when the code is correct.
     *
     * @return array{id: string, verified: bool, status: string, attempts_left: int, expires_at: string, message: string}
     */
    public function verifyOtp(string $to, string $code): array
    {
        // A verify request is not retried: every try counts as an attempt.
        return (array) $this->request('POST', '/v1/otp/verify', ['to' => $to, 'code' => $code], null, false);
    }

    /** Check a code by the id which sendOtp() returned. */
    public function verifyOtpById(string $id, string $code): array
    {
        return (array) $this->request('POST', '/v1/otp/verify', ['id' => $id, 'code' => $code], null, false);
    }

    /** Get a message and its status. */
    public function getMessage(string $id): array
    {
        return (array) $this->request('GET', '/v1/messages/' . rawurlencode($id));
    }

    /** The templates of your account. */
    public function templates(): array
    {
        return (array) $this->request('GET', '/v1/templates');
    }

    /** The project of the API key under 'project', and the phones it can send from under 'phones'. */
    public function project(): array
    {
        return (array) $this->request('GET', '/v1/projects/current');
    }

    /** The number of sent, delivered and failed messages per day, project and phone. */
    public function report(?int $days = null, ?string $owner = null): array
    {
        $query = array_filter(['days' => $days, 'owner' => $owner], fn ($value) => $value !== null);
        return (array) $this->request('GET', '/v1/reports' . ($query ? '?' . http_build_query($query) : ''));
    }

    /**
     * Call any endpoint of the API. Returns the data field of the response.
     *
     * @param bool|null $retry Whether a failed request is tried again. By default GET requests and requests with an
     *                         idempotency key are.
     */
    public function request(string $method, string $path, ?array $body = null, ?string $idempotencyKey = null, ?bool $retry = null): mixed
    {
        $canRetry = $retry ?? ($method === 'GET' || $idempotencyKey !== null);
        $attempts = $canRetry ? $this->maxRetries + 1 : 1;
        $last = null;
        for ($attempt = 0; $attempt < $attempts; $attempt++) {
            if ($attempt > 0) {
                usleep($this->backoff($attempt, $last?->retryAfter));
            }
            try {
                return $this->call($method, $path, $body, $idempotencyKey);
            } catch (SigmaMsgException $e) {
                $last = $e;
                $retryable = $e instanceof ConnectionException || in_array($e->status, self::RETRY_STATUSES, true);
                if (!$retryable || $attempt === $attempts - 1) {
                    throw $e;
                }
            }
        }
        throw $last;
    }

    private function post(string $path, array $body, array $options): array
    {
        $key = isset($options['idempotency_key']) && $options['idempotency_key'] !== ''
            ? (string) $options['idempotency_key']
            : $this->uuid();
        return (array) $this->request('POST', $path, $body, $key);
    }

    private function call(string $method, string $path, ?array $body, ?string $idempotencyKey): mixed
    {
        $headers = [
            'x-api-key: ' . $this->apiKey,
            'Accept: application/json',
            'User-Agent: sigmamsg-php/' . self::VERSION,
        ];
        if ($idempotencyKey !== null) {
            $headers[] = 'Idempotency-Key: ' . $idempotencyKey;
        }

        $curl = curl_init($this->baseUrl . $path);
        $responseHeaders = [];
        curl_setopt_array($curl, [
            CURLOPT_CUSTOMREQUEST => $method,
            CURLOPT_RETURNTRANSFER => true,
            CURLOPT_TIMEOUT => $this->timeout,
            CURLOPT_CONNECTTIMEOUT => min(10, $this->timeout),
            CURLOPT_HEADERFUNCTION => function ($curl, string $line) use (&$responseHeaders): int {
                $parts = explode(':', $line, 2);
                if (count($parts) === 2) {
                    $responseHeaders[strtolower(trim($parts[0]))] = trim($parts[1]);
                }
                return strlen($line);
            },
        ]);
        if ($body !== null) {
            $headers[] = 'Content-Type: application/json';
            curl_setopt($curl, CURLOPT_POSTFIELDS, json_encode($body, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_THROW_ON_ERROR));
        }
        curl_setopt($curl, CURLOPT_HTTPHEADER, $headers);

        $text = curl_exec($curl);
        if ($text === false) {
            $error = curl_error($curl);
            $timedOut = curl_errno($curl) === CURLE_OPERATION_TIMEDOUT;
            throw new ConnectionException($timedOut
                ? "SigmaMsg did not answer within {$this->timeout} seconds"
                : "Cannot reach SigmaMsg at {$this->baseUrl}: {$error}");
        }
        $status = (int) curl_getinfo($curl, CURLINFO_RESPONSE_CODE);

        $payload = $text === '' ? null : json_decode((string) $text, true);
        if ($status >= 200 && $status < 300) {
            return is_array($payload) && array_key_exists('data', $payload) ? $payload['data'] : $payload;
        }

        $data = is_array($payload) ? ($payload['data'] ?? null) : null;
        $retryAfter = null;
        if (is_array($data) && isset($data['retry_after']) && is_numeric($data['retry_after'])) {
            $retryAfter = (int) $data['retry_after'];
        } elseif (isset($responseHeaders['retry-after']) && ctype_digit($responseHeaders['retry-after'])) {
            $retryAfter = (int) $responseHeaders['retry-after'];
        }
        $message = is_array($payload) && is_string($payload['message'] ?? null)
            ? $payload['message']
            : "SigmaMsg returned HTTP {$status}";
        $class = self::ERRORS[$status] ?? SigmaMsgException::class;
        throw new $class($message, $status, $data, $retryAfter);
    }

    private function messageFields(array $options): array
    {
        $fields = [];
        if (!empty($options['from'])) {
            $fields['from'] = $options['from'];
        }
        if (!empty($options['request_id'])) {
            $fields['request_id'] = $options['request_id'];
        }
        if (!empty($options['send_at'])) {
            $fields['send_at'] = $options['send_at'] instanceof \DateTimeInterface
                ? $options['send_at']->format(\DateTimeInterface::RFC3339)
                : $options['send_at'];
        }
        if (!empty($options['attachments'])) {
            $fields['attachments'] = array_values($options['attachments']);
        }
        return $fields;
    }

    private function strings(array $variables): array|object
    {
        $values = [];
        foreach ($variables as $key => $value) {
            $values[(string) $key] = is_bool($value) ? ($value ? 'true' : 'false') : (string) $value;
        }
        // An empty PHP array is a JSON list. The API needs an object.
        return $values === [] ? new \stdClass() : $values;
    }

    private function backoff(int $attempt, ?int $retryAfter): int
    {
        if ($retryAfter !== null && $retryAfter > 0 && $retryAfter <= 10) {
            return $retryAfter * 1_000_000;
        }
        return 500_000 * (2 ** ($attempt - 1)) + random_int(0, 250_000);
    }

    private function uuid(): string
    {
        $bytes = random_bytes(16);
        $bytes[6] = chr((ord($bytes[6]) & 0x0f) | 0x40);
        $bytes[8] = chr((ord($bytes[8]) & 0x3f) | 0x80);
        return vsprintf('%s%s-%s-%s-%s-%s%s%s', str_split(bin2hex($bytes), 4));
    }
}
}

namespace SigmaMsg\Laravel {

if (class_exists(\Illuminate\Support\ServiceProvider::class)) {
    /**
     * Registers the SigmaMsg client in Laravel. It reads SIGMAMSG_API_KEY, SIGMAMSG_BASE_URL, SIGMAMSG_TIMEOUT and
     * SIGMAMSG_MAX_RETRIES, or the keys api_key, base_url, timeout and max_retries of config/sigmamsg.php.
     */
    class SigmaMsgServiceProvider extends \Illuminate\Support\ServiceProvider
    {
        public function register(): void
        {
            // Like mergeConfigFrom(): once the configuration is cached it already has these values.
            $cached = $this->app instanceof \Illuminate\Contracts\Foundation\CachesConfiguration
                && $this->app->configurationIsCached();
            if (!$cached) {
                $config = $this->app['config'];
                $config->set('sigmamsg', array_merge([
                    'api_key' => env('SIGMAMSG_API_KEY', ''),
                    'base_url' => env('SIGMAMSG_BASE_URL', \SigmaMsg\Client::DEFAULT_BASE_URL),
                    'timeout' => (int) env('SIGMAMSG_TIMEOUT', 30),
                    'max_retries' => (int) env('SIGMAMSG_MAX_RETRIES', 2),
                ], (array) $config->get('sigmamsg', [])));
            }

            $this->app->singleton(\SigmaMsg\Client::class, function ($app): \SigmaMsg\Client {
                $config = (array) $app['config']->get('sigmamsg', []);
                return new \SigmaMsg\Client(
                    (string) ($config['api_key'] ?? ''),
                    $config['base_url'] ?? null,
                    (int) ($config['timeout'] ?? 30),
                    (int) ($config['max_retries'] ?? 2),
                );
            });
            $this->app->alias(\SigmaMsg\Client::class, 'sigmamsg');
        }
    }
}

}

namespace SigmaMsg\Laravel\Facades {

if (class_exists(\Illuminate\Support\Facades\Facade::class)) {
    /**
     * SigmaMsg::send('+971500000000', 'Your order is on the way');
     *
     * @method static array send(string $to, string $content, array $options = [])
     * @method static array sendTemplate(string $to, string $template, array $variables = [], array $options = [])
     * @method static array sendBulk(array $to, string $content, array $options = [])
     * @method static array sendBulkTemplate(array $to, string $template, array $variables = [], array $options = [])
     * @method static array sendOtp(string $to, array $options = [])
     * @method static array verifyOtp(string $to, string $code)
     * @method static array verifyOtpById(string $id, string $code)
     * @method static array getMessage(string $id)
     * @method static array templates()
     * @method static array project()
     * @method static array report(?int $days = null, ?string $owner = null)
     * @method static mixed request(string $method, string $path, ?array $body = null, ?string $idempotencyKey = null, ?bool $retry = null)
     *
     * @see \SigmaMsg\Client
     */
    class SigmaMsg extends \Illuminate\Support\Facades\Facade
    {
        protected static function getFacadeAccessor(): string
        {
            return 'sigmamsg';
        }
    }
}

}
