package com.cybersigmacs.sigmamsg;

import java.io.IOException;
import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.net.http.HttpTimeoutException;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.time.Instant;
import java.util.ArrayList;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.UUID;
import java.util.concurrent.ThreadLocalRandom;

/**
 * SigmaMsg SDK for Java 11 or newer. One file, no dependencies.
 *
 * <pre>{@code
 * SigmaMsg sms = new SigmaMsg(System.getenv("SIGMAMSG_API_KEY"));
 * sms.send("+971500000000", "Hello from SigmaMsg");
 * }</pre>
 *
 * <p>Objects in the responses are returned as {@code Map<String, Object>}, arrays as {@code List<Object>}, numbers as
 * {@code Long} or {@code Double}.
 */
public final class SigmaMsg {

    public static final String VERSION = "1.0.0";
    public static final String DEFAULT_BASE_URL = "https://sms.cybersigmacs.com";

    // Statuses which mean the request did not reach the API, or the API asks to try again.
    private static final Set<Integer> RETRY_STATUSES = Set.of(409, 502, 503, 504);

    private final String apiKey;
    private final String baseUrl;
    private final Duration timeout;
    private final int maxRetries;
    private final HttpClient http;

    /** A client for the server at {@link #DEFAULT_BASE_URL}. */
    public SigmaMsg(String apiKey) {
        this(apiKey, DEFAULT_BASE_URL);
    }

    /** A client for your SigmaMsg server. */
    public SigmaMsg(String apiKey, String baseUrl) {
        this(apiKey, baseUrl, Duration.ofSeconds(30), 2);
    }

    /**
     * @param apiKey the API key of your project. It starts with sk_.
     * @param baseUrl the address of your SigmaMsg server
     * @param timeout how long to wait for an answer
     * @param maxRetries how often a failed request is tried again when that is safe
     */
    public SigmaMsg(String apiKey, String baseUrl, Duration timeout, int maxRetries) {
        if (apiKey == null || apiKey.isEmpty()) {
            throw new SigmaMsgException("An API key is required. Create one on the Projects page.", 0, null, null);
        }
        this.apiKey = apiKey;
        String url = baseUrl == null || baseUrl.isEmpty() ? DEFAULT_BASE_URL : baseUrl;
        while (url.endsWith("/")) {
            url = url.substring(0, url.length() - 1);
        }
        this.baseUrl = url;
        this.timeout = timeout;
        this.maxRetries = Math.max(0, maxRetries);
        this.http = HttpClient.newBuilder().connectTimeout(timeout).build();
    }

    /** Options of a message. */
    public static Options options() {
        return new Options();
    }

    /** Options of a one-time password. */
    public static OtpOptions otpOptions() {
        return new OtpOptions();
    }

    // ------------------------------------------------------------------ messages

    /** Send an SMS. SigmaMsg picks the phone. */
    public Map<String, Object> send(String to, String content) {
        return send(to, content, options());
    }

    /** Send an SMS. SigmaMsg picks the phone unless {@link Options#from(String)} is set. */
    public Map<String, Object> send(String to, String content, Options options) {
        Map<String, Object> body = new LinkedHashMap<>();
        body.put("to", to);
        body.put("content", content);
        options.addTo(body);
        return asObject(post("/v1/messages/send", body, options.idempotencyKey));
    }

    /** Send an SMS made from a template, for example order-shipped. */
    public Map<String, Object> sendTemplate(String to, String template, Map<String, ?> variables) {
        return sendTemplate(to, template, variables, options());
    }

    /** Send an SMS made from a template, for example order-shipped. */
    public Map<String, Object> sendTemplate(String to, String template, Map<String, ?> variables, Options options) {
        Map<String, Object> body = new LinkedHashMap<>();
        body.put("to", to);
        body.put("template", template);
        body.put("variables", strings(variables));
        options.addTo(body);
        return asObject(post("/v1/messages/send", body, options.idempotencyKey));
    }

    /** Send the same text to up to 1000 phone numbers. */
    public List<Object> sendBulk(List<String> to, String content) {
        return sendBulk(to, content, options());
    }

    /** Send the same text to up to 1000 phone numbers. */
    public List<Object> sendBulk(List<String> to, String content, Options options) {
        Map<String, Object> body = new LinkedHashMap<>();
        body.put("to", to);
        body.put("content", content);
        options.addTo(body);
        return asList(post("/v1/messages/bulk-send", body, options.idempotencyKey));
    }

    /** Send a template to up to 1000 phone numbers. */
    public List<Object> sendBulkTemplate(List<String> to, String template, Map<String, ?> variables, Options options) {
        Map<String, Object> body = new LinkedHashMap<>();
        body.put("to", to);
        body.put("template", template);
        body.put("variables", strings(variables));
        options.addTo(body);
        return asList(post("/v1/messages/bulk-send", body, options.idempotencyKey));
    }

    /** Get a message and its status. */
    public Map<String, Object> getMessage(String id) {
        return asObject(request("GET", "/v1/messages/" + encode(id), null, null, null));
    }

    // ------------------------------------------------------------------ OTP

    /** Send a one-time password. SigmaMsg creates the code and checks it with {@link #verifyOtp}. */
    public Map<String, Object> sendOtp(String to) {
        return sendOtp(to, otpOptions());
    }

    /** Send a one-time password with your own length, expiry, text or template. */
    public Map<String, Object> sendOtp(String to, OtpOptions options) {
        Map<String, Object> body = new LinkedHashMap<>();
        body.put("to", to);
        options.addTo(body);
        return asObject(post("/v1/otp/send", body, options.idempotencyKey));
    }

    /** Check the code a user entered. The result has verified=true when the code is correct. */
    public Map<String, Object> verifyOtp(String to, String code) {
        Map<String, Object> body = new LinkedHashMap<>();
        body.put("to", to);
        body.put("code", code == null ? "" : code);
        // A verify request is not retried: every try counts as an attempt.
        return asObject(request("POST", "/v1/otp/verify", body, null, false));
    }

    /** Check a code by the id which {@link #sendOtp} returned. */
    public Map<String, Object> verifyOtpById(String id, String code) {
        Map<String, Object> body = new LinkedHashMap<>();
        body.put("id", id);
        body.put("code", code == null ? "" : code);
        return asObject(request("POST", "/v1/otp/verify", body, null, false));
    }

    // ------------------------------------------------------------------ other

    /** The templates of your account. */
    public List<Object> templates() {
        return asList(request("GET", "/v1/templates", null, null, null));
    }

    /** The project of the API key under "project", and the phones it can send from under "phones". */
    public Map<String, Object> project() {
        return asObject(request("GET", "/v1/projects/current", null, null, null));
    }

    /** The number of sent, delivered and failed messages of the last days, 1 to 90. */
    public Map<String, Object> report(int days) {
        return asObject(request("GET", "/v1/reports?days=" + days, null, null, null));
    }

    /**
     * Call any endpoint of the API.
     *
     * @param method the HTTP method
     * @param path for example /v1/messages/send
     * @param body the JSON body, or null
     * @param idempotencyKey the Idempotency-Key header, or null
     * @param retry whether a failed request is tried again, or null to retry GET requests and requests with an
     *     idempotency key
     * @return the data field of the response
     */
    public Object request(String method, String path, Object body, String idempotencyKey, Boolean retry) {
        boolean canRetry = retry != null ? retry : ("GET".equals(method) || idempotencyKey != null);
        int attempts = canRetry ? maxRetries + 1 : 1;
        SigmaMsgException last = null;
        for (int attempt = 0; attempt < attempts; attempt++) {
            if (attempt > 0) {
                sleep(backoff(attempt, last == null ? null : last.getRetryAfter()));
            }
            try {
                return call(method, path, body, idempotencyKey);
            } catch (SigmaMsgException e) {
                last = e;
                boolean retryable = e instanceof ConnectionException || RETRY_STATUSES.contains(e.getStatus());
                if (!retryable || attempt == attempts - 1) {
                    throw e;
                }
            }
        }
        throw last;
    }

    private Object post(String path, Map<String, Object> body, String idempotencyKey) {
        return request("POST", path, body, idempotencyKey == null ? UUID.randomUUID().toString() : idempotencyKey, null);
    }

    private Object call(String method, String path, Object body, String idempotencyKey) {
        HttpRequest.Builder builder = HttpRequest.newBuilder(URI.create(baseUrl + path))
                .timeout(timeout)
                .header("x-api-key", apiKey)
                .header("Accept", "application/json")
                .header("User-Agent", "sigmamsg-java/" + VERSION);
        if (idempotencyKey != null) {
            builder.header("Idempotency-Key", idempotencyKey);
        }
        if (body != null) {
            builder.header("Content-Type", "application/json");
            builder.method(method, HttpRequest.BodyPublishers.ofString(Json.write(body), StandardCharsets.UTF_8));
        } else {
            builder.method(method, HttpRequest.BodyPublishers.noBody());
        }

        HttpResponse<String> response;
        try {
            response = http.send(builder.build(), HttpResponse.BodyHandlers.ofString(StandardCharsets.UTF_8));
        } catch (HttpTimeoutException e) {
            throw new ConnectionException("SigmaMsg did not answer within " + timeout.toMillis() + " ms", e);
        } catch (IOException e) {
            throw new ConnectionException("Cannot reach SigmaMsg at " + baseUrl + ": " + e.getMessage(), e);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new ConnectionException("The request to SigmaMsg was interrupted", e);
        }

        Object payload = null;
        String text = response.body();
        if (text != null && !text.isBlank()) {
            try {
                payload = Json.parse(text);
            } catch (IllegalArgumentException e) {
                payload = null;
            }
        }
        Map<String, Object> object = payload instanceof Map ? asObject(payload) : Collections.emptyMap();

        int status = response.statusCode();
        if (status >= 200 && status < 300) {
            return object.containsKey("data") ? object.get("data") : payload;
        }

        Object data = object.get("data");
        Integer retryAfter = null;
        if (data instanceof Map && ((Map<?, ?>) data).get("retry_after") instanceof Number) {
            retryAfter = ((Number) ((Map<?, ?>) data).get("retry_after")).intValue();
        } else {
            String header = response.headers().firstValue("Retry-After").orElse("");
            if (header.matches("\\d+")) {
                retryAfter = Integer.parseInt(header);
            }
        }
        String message = object.get("message") instanceof String
                ? (String) object.get("message")
                : "SigmaMsg returned HTTP " + status;
        switch (status) {
            case 401:
                throw new AuthenticationException(message, status, data, retryAfter);
            case 403:
                throw new ForbiddenException(message, status, data, retryAfter);
            case 404:
                throw new NotFoundException(message, status, data, retryAfter);
            case 409:
                throw new ConflictException(message, status, data, retryAfter);
            case 422:
                throw new ValidationException(message, status, data, retryAfter);
            case 429:
                throw new RateLimitException(message, status, data, retryAfter);
            default:
                throw new SigmaMsgException(message, status, data, retryAfter);
        }
    }

    private static long backoff(int attempt, Integer retryAfter) {
        if (retryAfter != null && retryAfter > 0 && retryAfter <= 10) {
            return retryAfter * 1000L;
        }
        return 500L * (1L << (attempt - 1)) + ThreadLocalRandom.current().nextLong(250);
    }

    private static void sleep(long millis) {
        try {
            Thread.sleep(millis);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new ConnectionException("The request to SigmaMsg was interrupted", e);
        }
    }

    private static String encode(String value) {
        return URLEncoder.encode(value, StandardCharsets.UTF_8).replace("+", "%20");
    }

    private static Map<String, String> strings(Map<String, ?> variables) {
        Map<String, String> values = new LinkedHashMap<>();
        if (variables != null) {
            variables.forEach((key, value) -> values.put(key, String.valueOf(value)));
        }
        return values;
    }

    @SuppressWarnings("unchecked")
    private static Map<String, Object> asObject(Object value) {
        return value instanceof Map ? (Map<String, Object>) value : Collections.emptyMap();
    }

    @SuppressWarnings("unchecked")
    private static List<Object> asList(Object value) {
        return value instanceof List ? (List<Object>) value : Collections.emptyList();
    }

    // ------------------------------------------------------------------ options

    /** Options of a message. */
    public static final class Options {
        private String from;
        private String sendAt;
        private String requestId;
        private String idempotencyKey;

        /** The phone which must send it. Leave it out and SigmaMsg picks one. */
        public Options from(String from) {
            this.from = from;
            return this;
        }

        /** Send it later. */
        public Options sendAt(Instant sendAt) {
            this.sendAt = sendAt.toString();
            return this;
        }

        /** Send it later, for example 2026-01-01T09:00:00+04:00. */
        public Options sendAt(String sendAt) {
            this.sendAt = sendAt;
            return this;
        }

        /** Your own ID, returned in every webhook event of the message. */
        public Options requestId(String requestId) {
            this.requestId = requestId;
            return this;
        }

        /** The same key never sends twice. A new key is made when it is not set. */
        public Options idempotencyKey(String idempotencyKey) {
            this.idempotencyKey = idempotencyKey;
            return this;
        }

        void addTo(Map<String, Object> body) {
            if (from != null && !from.isEmpty()) body.put("from", from);
            if (sendAt != null) body.put("send_at", sendAt);
            if (requestId != null) body.put("request_id", requestId);
        }
    }

    /** Options of a one-time password. */
    public static final class OtpOptions {
        private String from;
        private String content;
        private String template;
        private Map<String, ?> variables;
        private Integer length;
        private Integer expiresIn;
        private Integer maxAttempts;
        private String idempotencyKey;

        public OtpOptions from(String from) {
            this.from = from;
            return this;
        }

        /** Your own text. It must contain {{code}}. */
        public OtpOptions content(String content) {
            this.content = content;
            return this;
        }

        /** A template which contains {{code}}. */
        public OtpOptions template(String template) {
            this.template = template;
            return this;
        }

        public OtpOptions variables(Map<String, ?> variables) {
            this.variables = variables;
            return this;
        }

        /** 4 to 10 digits, 6 by default. */
        public OtpOptions length(int length) {
            this.length = length;
            return this;
        }

        /** Seconds, 30 to 3600, 300 by default. */
        public OtpOptions expiresIn(int seconds) {
            this.expiresIn = seconds;
            return this;
        }

        /** Wrong codes allowed, 1 to 10, 5 by default. */
        public OtpOptions maxAttempts(int maxAttempts) {
            this.maxAttempts = maxAttempts;
            return this;
        }

        public OtpOptions idempotencyKey(String idempotencyKey) {
            this.idempotencyKey = idempotencyKey;
            return this;
        }

        void addTo(Map<String, Object> body) {
            if (from != null) body.put("from", from);
            if (content != null) body.put("content", content);
            if (template != null) body.put("template", template);
            if (variables != null) body.put("variables", strings(variables));
            if (length != null) body.put("length", length);
            if (expiresIn != null) body.put("expires_in", expiresIn);
            if (maxAttempts != null) body.put("max_attempts", maxAttempts);
        }
    }

    // ------------------------------------------------------------------ errors

    /** The base class of every error the SDK throws. */
    public static class SigmaMsgException extends RuntimeException {
        private static final long serialVersionUID = 1L;

        private final int status;
        private final transient Object data;
        private final Integer retryAfter;

        public SigmaMsgException(String message, int status, Object data, Integer retryAfter) {
            super(message);
            this.status = status;
            this.data = data;
            this.retryAfter = retryAfter;
        }

        SigmaMsgException(String message, Throwable cause) {
            super(message, cause);
            this.status = 0;
            this.data = null;
            this.retryAfter = null;
        }

        /** The HTTP status code, or 0 when the API could not be reached. */
        public int getStatus() {
            return status;
        }

        /** The data field of the error response. */
        public Object getData() {
            return data;
        }

        /** Seconds to wait before trying again, when the API says so, or null. */
        public Integer getRetryAfter() {
            return retryAfter;
        }
    }

    /** 401: the API key is missing or wrong. */
    public static class AuthenticationException extends SigmaMsgException {
        private static final long serialVersionUID = 1L;

        public AuthenticationException(String message, int status, Object data, Integer retryAfter) {
            super(message, status, data, retryAfter);
        }
    }

    /** 403: the key is disabled, not allowed from this IP address, or cannot call this endpoint. */
    public static class ForbiddenException extends SigmaMsgException {
        private static final long serialVersionUID = 1L;

        public ForbiddenException(String message, int status, Object data, Integer retryAfter) {
            super(message, status, data, retryAfter);
        }
    }

    /** 404: the message, template or code does not exist. */
    public static class NotFoundException extends SigmaMsgException {
        private static final long serialVersionUID = 1L;

        public NotFoundException(String message, int status, Object data, Integer retryAfter) {
            super(message, status, data, retryAfter);
        }
    }

    /** 409: a request with the same Idempotency-Key is still running. */
    public static class ConflictException extends SigmaMsgException {
        private static final long serialVersionUID = 1L;

        public ConflictException(String message, int status, Object data, Integer retryAfter) {
            super(message, status, data, retryAfter);
        }
    }

    /** 422: a field is wrong. {@link #getErrors()} has the problems of each field. */
    public static class ValidationException extends SigmaMsgException {
        private static final long serialVersionUID = 1L;

        public ValidationException(String message, int status, Object data, Integer retryAfter) {
            super(message, status, data, retryAfter);
        }

        /** The problems of each field. */
        public Map<String, Object> getErrors() {
            return asObject(getData());
        }
    }

    /** 429: a limit was reached. Wait {@link #getRetryAfter()} seconds. */
    public static class RateLimitException extends SigmaMsgException {
        private static final long serialVersionUID = 1L;

        public RateLimitException(String message, int status, Object data, Integer retryAfter) {
            super(message, status, data, retryAfter);
        }
    }

    /** The API could not be reached or did not answer in time. */
    public static class ConnectionException extends SigmaMsgException {
        private static final long serialVersionUID = 1L;

        public ConnectionException(String message, Throwable cause) {
            super(message, cause);
        }
    }

    // ------------------------------------------------------------------ JSON

    /** A small JSON writer and parser, so the SDK needs no dependencies. */
    static final class Json {
        private final String text;
        private int index;

        private Json(String text) {
            this.text = text;
        }

        static Object parse(String text) {
            Json json = new Json(text);
            json.skipWhitespace();
            Object value = json.readValue();
            json.skipWhitespace();
            if (json.index != text.length()) {
                throw new IllegalArgumentException("Unexpected text after the JSON value at " + json.index);
            }
            return value;
        }

        static String write(Object value) {
            StringBuilder out = new StringBuilder();
            write(out, value);
            return out.toString();
        }

        private static void write(StringBuilder out, Object value) {
            if (value == null) {
                out.append("null");
            } else if (value instanceof String) {
                writeString(out, (String) value);
            } else if (value instanceof Number || value instanceof Boolean) {
                out.append(value);
            } else if (value instanceof Map) {
                out.append('{');
                boolean first = true;
                for (Map.Entry<?, ?> entry : ((Map<?, ?>) value).entrySet()) {
                    if (!first) out.append(',');
                    first = false;
                    writeString(out, String.valueOf(entry.getKey()));
                    out.append(':');
                    write(out, entry.getValue());
                }
                out.append('}');
            } else if (value instanceof Iterable) {
                out.append('[');
                boolean first = true;
                for (Object item : (Iterable<?>) value) {
                    if (!first) out.append(',');
                    first = false;
                    write(out, item);
                }
                out.append(']');
            } else {
                writeString(out, value.toString());
            }
        }

        private static void writeString(StringBuilder out, String value) {
            out.append('"');
            for (int i = 0; i < value.length(); i++) {
                char c = value.charAt(i);
                switch (c) {
                    case '"':
                        out.append("\\\"");
                        break;
                    case '\\':
                        out.append("\\\\");
                        break;
                    case '\n':
                        out.append("\\n");
                        break;
                    case '\r':
                        out.append("\\r");
                        break;
                    case '\t':
                        out.append("\\t");
                        break;
                    default:
                        if (c < 0x20) {
                            out.append(String.format("\\u%04x", (int) c));
                        } else {
                            out.append(c);
                        }
                }
            }
            out.append('"');
        }

        private Object readValue() {
            if (index >= text.length()) throw error("a value");
            char c = text.charAt(index);
            switch (c) {
                case '{':
                    return readObject();
                case '[':
                    return readArray();
                case '"':
                    return readString();
                case 't':
                    expect("true");
                    return Boolean.TRUE;
                case 'f':
                    expect("false");
                    return Boolean.FALSE;
                case 'n':
                    expect("null");
                    return null;
                default:
                    return readNumber();
            }
        }

        private Map<String, Object> readObject() {
            Map<String, Object> object = new LinkedHashMap<>();
            index++;
            skipWhitespace();
            if (peek() == '}') {
                index++;
                return object;
            }
            while (true) {
                skipWhitespace();
                if (peek() != '"') throw error("a key");
                String key = readString();
                skipWhitespace();
                if (peek() != ':') throw error("':'");
                index++;
                skipWhitespace();
                object.put(key, readValue());
                skipWhitespace();
                char c = peek();
                index++;
                if (c == '}') return object;
                if (c != ',') throw error("',' or '}'");
            }
        }

        private List<Object> readArray() {
            List<Object> array = new ArrayList<>();
            index++;
            skipWhitespace();
            if (peek() == ']') {
                index++;
                return array;
            }
            while (true) {
                skipWhitespace();
                array.add(readValue());
                skipWhitespace();
                char c = peek();
                index++;
                if (c == ']') return array;
                if (c != ',') throw error("',' or ']'");
            }
        }

        private String readString() {
            StringBuilder out = new StringBuilder();
            index++;
            while (index < text.length()) {
                char c = text.charAt(index++);
                if (c == '"') return out.toString();
                if (c != '\\') {
                    out.append(c);
                    continue;
                }
                if (index >= text.length()) break;
                char escaped = text.charAt(index++);
                switch (escaped) {
                    case 'b':
                        out.append('\b');
                        break;
                    case 'f':
                        out.append('\f');
                        break;
                    case 'n':
                        out.append('\n');
                        break;
                    case 'r':
                        out.append('\r');
                        break;
                    case 't':
                        out.append('\t');
                        break;
                    case 'u':
                        if (index + 4 > text.length()) throw error("four hex digits");
                        out.append((char) Integer.parseInt(text.substring(index, index + 4), 16));
                        index += 4;
                        break;
                    default:
                        out.append(escaped);
                }
            }
            throw error("the end of the string");
        }

        private Number readNumber() {
            int start = index;
            while (index < text.length() && "+-0123456789.eE".indexOf(text.charAt(index)) >= 0) {
                index++;
            }
            String number = text.substring(start, index);
            if (number.isEmpty()) throw error("a value");
            try {
                if (number.contains(".") || number.contains("e") || number.contains("E")) {
                    return Double.parseDouble(number);
                }
                return Long.parseLong(number);
            } catch (NumberFormatException e) {
                throw error("a number");
            }
        }

        private void expect(String word) {
            if (!text.startsWith(word, index)) throw error(word);
            index += word.length();
        }

        private char peek() {
            if (index >= text.length()) throw error("more JSON");
            return text.charAt(index);
        }

        private void skipWhitespace() {
            while (index < text.length() && Character.isWhitespace(text.charAt(index))) {
                index++;
            }
        }

        private IllegalArgumentException error(String expected) {
            return new IllegalArgumentException("Invalid JSON: expected " + expected + " at " + index);
        }
    }
}
