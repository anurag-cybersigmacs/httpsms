package com.cybersigmacs.sigmamsg;

import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.concurrent.atomic.AtomicReference;
import java.util.function.BiFunction;

/** Tests of the SDK against a fake SigmaMsg API. Run it with `java` after compiling, no test library is needed. */
public final class SigmaMsgTest {

    static final class Request {
        final String method;
        final String path;
        final Map<String, List<String>> headers;
        final Object body;

        Request(String method, String path, Map<String, List<String>> headers, Object body) {
            this.method = method;
            this.path = path;
            this.headers = headers;
            this.body = body;
        }

        String header(String name) {
            for (Map.Entry<String, List<String>> entry : headers.entrySet()) {
                if (entry.getKey().equalsIgnoreCase(name)) return entry.getValue().get(0);
            }
            return null;
        }
    }

    static final class Answer {
        final int status;
        final String body;
        final String retryAfter;

        Answer(int status, String body, String retryAfter) {
            this.status = status;
            this.body = body;
            this.retryAfter = retryAfter;
        }
    }

    static final List<Request> requests = new ArrayList<>();
    static final AtomicReference<BiFunction<Request, Integer, Answer>> respond = new AtomicReference<>();
    static int passed = 0;

    public static void main(String[] args) throws Exception {
        HttpServer server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
        server.createContext("/", exchange -> {
            String raw = new String(exchange.getRequestBody().readAllBytes(), StandardCharsets.UTF_8);
            String path = exchange.getRequestURI().getRawPath();
            if (exchange.getRequestURI().getRawQuery() != null) path += "?" + exchange.getRequestURI().getRawQuery();
            Request request = new Request(exchange.getRequestMethod(), path, exchange.getRequestHeaders(),
                    raw.isEmpty() ? null : SigmaMsg.Json.parse(raw));
            Answer answer;
            synchronized (requests) {
                requests.add(request);
                answer = respond.get().apply(request, requests.size());
            }
            byte[] bytes = answer.body.getBytes(StandardCharsets.UTF_8);
            exchange.getResponseHeaders().add("Content-Type", "application/json");
            if (answer.retryAfter != null) exchange.getResponseHeaders().add("Retry-After", answer.retryAfter);
            exchange.sendResponseHeaders(answer.status, bytes.length);
            try (OutputStream out = exchange.getResponseBody()) {
                out.write(bytes);
            }
        });
        server.start();
        String url = "http://127.0.0.1:" + server.getAddress().getPort() + "/";
        try {
            run(url);
        } finally {
            server.stop(0);
        }
        System.out.println(passed + " tests passed");
    }

    static void reset() {
        requests.clear();
        respond.set((request, count) -> new Answer(200, "{\"status\":\"success\",\"data\":{\"id\":\"m1\"}}", null));
    }

    @SuppressWarnings("unchecked")
    static void run(String url) throws IOException {
        SigmaMsg sms = new SigmaMsg("sk_test", url, Duration.ofSeconds(5), 2);

        test("send", () -> {
            Map<String, Object> message = sms.send("+971500000000", "Hello \"world\"\n");
            check("m1".equals(message.get("id")), "returns the data");
            Request request = requests.get(0);
            check("POST".equals(request.method) && "/v1/messages/send".equals(request.path), "posts to send");
            check("sk_test".equals(request.header("x-api-key")), "sends the API key");
            check(request.header("Idempotency-Key").length() == 36, "adds an idempotency key");
            check(request.header("User-Agent").startsWith("sigmamsg-java/"), "sends a user agent");
            Map<String, Object> body = (Map<String, Object>) request.body;
            check("Hello \"world\"\n".equals(body.get("content")) && "+971500000000".equals(body.get("to")), "body");
            check(!body.containsKey("from"), "no from");
        });

        test("send options", () -> {
            sms.send("+971500000000", "Hello", SigmaMsg.options().from("+971501110000").requestId("order-1")
                    .sendAt("2026-01-01T09:00:00Z").idempotencyKey("order-1-shipped"));
            Request request = requests.get(0);
            Map<String, Object> body = (Map<String, Object>) request.body;
            check("order-1-shipped".equals(request.header("Idempotency-Key")), "uses the given key");
            check("+971501110000".equals(body.get("from")), "from");
            check("order-1".equals(body.get("request_id")), "request_id");
            check("2026-01-01T09:00:00Z".equals(body.get("send_at")), "send_at");
        });

        test("templates and bulk", () -> {
            sms.sendTemplate("+971500000000", "order-shipped", Map.of("total", 42));
            sms.sendBulk(List.of("+971500000000", "+971500000001"), "Hi");
            Map<String, Object> template = (Map<String, Object>) requests.get(0).body;
            check("order-shipped".equals(template.get("template")), "template");
            check("42".equals(((Map<String, Object>) template.get("variables")).get("total")), "values are text");
            check("/v1/messages/bulk-send".equals(requests.get(1).path), "bulk path");
            check(((List<Object>) ((Map<String, Object>) requests.get(1).body).get("to")).size() == 2, "bulk to");
        });

        test("otp", () -> {
            sms.sendOtp("+971500000000", SigmaMsg.otpOptions().length(4).expiresIn(120).maxAttempts(3));
            respond.set((request, count) -> new Answer(200,
                    "{\"status\":\"success\",\"data\":{\"verified\":true,\"attempts_left\":4}}", null));
            Map<String, Object> result = sms.verifyOtp("+971500000000", "123456");
            sms.verifyOtpById("otp-1", "123456");
            Map<String, Object> send = (Map<String, Object>) requests.get(0).body;
            check("/v1/otp/send".equals(requests.get(0).path), "otp path");
            check(Long.valueOf(4).equals(send.get("length")) && Long.valueOf(120).equals(send.get("expires_in")),
                    "otp options");
            check(Boolean.TRUE.equals(result.get("verified")), "verified");
            check(Long.valueOf(4).equals(result.get("attempts_left")), "numbers are Long");
            check(requests.get(1).header("Idempotency-Key") == null, "verify has no idempotency key");
            check("otp-1".equals(((Map<String, Object>) requests.get(2).body).get("id")), "verify by id");
        });

        test("gets", () -> {
            sms.getMessage("a b");
            sms.project();
            sms.report(7);
            check("/v1/messages/a%20b".equals(requests.get(0).path), "message path " + requests.get(0).path);
            check("/v1/projects/current".equals(requests.get(1).path), "project path");
            check("/v1/reports?days=7".equals(requests.get(2).path), "report path");
            check("GET".equals(requests.get(0).method), "GET");
        });

        test("errors", () -> {
            respond.set((request, count) -> new Answer(422,
                    "{\"status\":\"error\",\"message\":\"bad\",\"data\":{\"to\":[\"The to field is required\"]}}", null));
            try {
                sms.send("", "Hi");
                check(false, "throws");
            } catch (SigmaMsg.ValidationException e) {
                check(e.getStatus() == 422 && "bad".equals(e.getMessage()), "status and message");
                check(e.getErrors().containsKey("to"), "errors");
            }
            respond.set((request, count) -> new Answer(403, "{\"status\":\"error\",\"message\":\"no\"}", null));
            try {
                sms.send("+971500000000", "Hi");
                check(false, "throws");
            } catch (SigmaMsg.ForbiddenException e) {
                check(e.getStatus() == 403, "forbidden");
            }
        });

        test("rate limit is not retried", () -> {
            respond.set((request, count) -> new Answer(429,
                    "{\"status\":\"error\",\"message\":\"too many\",\"data\":{\"retry_after\":18}}", "18"));
            try {
                sms.send("+971500000000", "Hi");
                check(false, "throws");
            } catch (SigmaMsg.RateLimitException e) {
                check(Integer.valueOf(18).equals(e.getRetryAfter()), "retry after");
            }
            check(requests.size() == 1, "one request");
        });

        test("retry keeps the idempotency key", () -> {
            respond.set((request, count) -> count == 1
                    ? new Answer(503, "{\"status\":\"error\",\"message\":\"down\"}", null)
                    : new Answer(200, "{\"status\":\"success\",\"data\":{\"id\":\"m2\"}}", null));
            Map<String, Object> message = sms.send("+971500000000", "Hi");
            check("m2".equals(message.get("id")), "second answer");
            check(requests.size() == 2, "two requests");
            check(requests.get(0).header("Idempotency-Key").equals(requests.get(1).header("Idempotency-Key")),
                    "same key");
        });

        test("verify is never retried", () -> {
            respond.set((request, count) -> new Answer(503, "{\"status\":\"error\",\"message\":\"down\"}", null));
            try {
                sms.verifyOtp("+971500000000", "123456");
                check(false, "throws");
            } catch (SigmaMsg.SigmaMsgException e) {
                check(e.getStatus() == 503, "503");
            }
            check(requests.size() == 1, "one request");
        });

        test("connection error", () -> {
            SigmaMsg offline = new SigmaMsg("sk_test", "http://127.0.0.1:1", Duration.ofSeconds(2), 0);
            try {
                offline.send("+971500000000", "Hi");
                check(false, "throws");
            } catch (SigmaMsg.ConnectionException e) {
                check(e.getStatus() == 0, "status 0");
            }
        });

        test("json", () -> {
            Object value = SigmaMsg.Json.parse("{\"a\":[1,2.5,true,null,\"x\\u00e9\\n\"],\"b\":{}}");
            Map<String, Object> object = (Map<String, Object>) value;
            List<Object> list = (List<Object>) object.get("a");
            check(Long.valueOf(1).equals(list.get(0)) && Double.valueOf(2.5).equals(list.get(1)), "numbers");
            check("xé\n".equals(list.get(4)), "strings");
            check("{\"a\":[1,2.5,true,null,\"xé\\n\"],\"b\":{}}".equals(SigmaMsg.Json.write(value)), "round trip");
        });

        test("api key is required", () -> {
            try {
                new SigmaMsg("");
                check(false, "throws");
            } catch (SigmaMsg.SigmaMsgException e) {
                check(true, "throws");
            }
        });
    }

    interface Body {
        void run() throws Exception;
    }

    static void test(String name, Body body) {
        reset();
        try {
            body.run();
            passed++;
            System.out.println("ok - " + name);
        } catch (Throwable e) {
            System.out.println("not ok - " + name + ": " + e.getMessage());
            throw new AssertionError(name, e);
        }
    }

    static void check(boolean condition, String what) {
        if (!condition) throw new AssertionError(what);
    }
}
