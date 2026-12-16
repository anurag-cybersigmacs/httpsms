# SigmaMsg for Java

One file, no dependencies, Java 11 or newer. Download
[SigmaMsg.java](https://sms.cybersigmacs.com/sdks/java/SigmaMsg.java) into
`src/main/java/com/cybersigmacs/sigmamsg/`, or build this folder with `mvn install`.

```java
import com.cybersigmacs.sigmamsg.SigmaMsg;
import java.util.List;
import java.util.Map;

SigmaMsg sms = new SigmaMsg(System.getenv("SIGMAMSG_API_KEY"), "https://sms.cybersigmacs.com");

sms.send("+971500000000", "Your order is on the way");
sms.send("+971500000000", "Your order is on the way", SigmaMsg.options().idempotencyKey("order-1042-shipped"));
sms.sendTemplate("+971500000000", "order-shipped", Map.of("name", "Sara", "order", "1042"));
sms.sendBulk(List.of("+971500000000", "+971500000001"), "We are open on Friday");

sms.sendOtp("+971500000000", SigmaMsg.otpOptions().length(6).expiresIn(300));
Map<String, Object> result = sms.verifyOtp("+971500000000", "123456");
if (Boolean.TRUE.equals(result.get("verified"))) {
    // log the user in
}

try {
    sms.send("+971500000000", "Hi");
} catch (SigmaMsg.RateLimitException e) {
    System.out.println("try again in " + e.getRetryAfter() + " seconds");
}
```

The client is safe to share between threads: make one in Spring as a `@Bean` and inject it.
Responses are `Map<String, Object>`; numbers are `Long` or `Double`.
See https://sms.cybersigmacs.com/docs for every field.
