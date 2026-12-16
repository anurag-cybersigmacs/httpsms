# SigmaMsg

SigmaMsg lets you use your Android phone as an SMS gateway to send and receive SMS messages.
You make a request to a simple HTTP API and it triggers your Android phone to send an SMS. SMS messages received on your Android phone can also be forwarded to your webhook endpoint.

<img width="1200" alt="SigmaMsg" src="web/public/header.png">

## Table Of Contents

- [Web UI](#web-ui)
- [API](#api)
- [Android App](#android-app)
- [Features](#features)
  - [End-to-end Encryption](#end-to-end-encryption)
  - [Webhook](#webhook)
  - [Back Pressure](#back-pressure)
  - [Message Expiration](#message-expiration)
- [Flows](#flows)
  - [Sending an SMS Message](#sending-an-sms-message)
- [Self Host Setup - Docker](#self-host-setup---docker)
  - [1. Setup Firebase](#1-setup-firebase)
  - [2. Setup SMTP Email service](#2-setup-smtp-email-service)
  - [3. Setup Cloudflare Turnstile](#3-setup-cloudflare-turnstile)
  - [4. Download the code](#4-download-the-code)
  - [5. Setup the environment variables](#5-setup-the-environment-variables)
  - [6. Build and Run](#6-build-and-run)
  - [7. Create the System User](#7-create-the-system-user)
  - [8. Build the Android App.](#8-build-the-android-app)
- [Integration Testing](#integration-testing)
- [License](#license)

## Web UI

The web interface is built using [Nuxt](https://nuxt.com/) and [Vuetify](https://vuetifyjs.com/en/).
It is generated as a single page application and served by nginx. The source code is in the [web](./web) directory.

## API

The API is built using [Fiber](https://gofiber.io/), Go and PostgreSQL. The source code is in the [api](./api) directory.
Authenticate every request with your API key in the `x-api-key` header:

```bash
# Sending an SMS message with cURL. Get your API key from the settings page.
curl --request POST 'https://your-server.example.com/v1/messages/send' \
  --header 'x-api-key: YOUR_API_KEY' \
  --header 'Content-Type: application/json' \
  --data '{
    "from": "+18005550199",
    "to": "+18005550100",
    "content": "This is a sample text message"
  }'
```

## Android App

The Android app is a native application built using Kotlin with material design principles. The source code is in the [android](./android) directory.
This app must be installed on an Android phone before you can start sending and receiving SMS messages.

## Features

### End-to-end Encryption

You can encrypt your messages end-to-end using the [AES-256 encryption](https://en.wikipedia.org/wiki/Advanced_Encryption_Standard)
algorithm. Your encryption key is stored only on your mobile phone so even the server has no way to view the
content of the SMS messages which are sent and received on your Android phone.

### Webhook

If you want to build advanced integrations, we support webhooks. The SigmaMsg platform can forward SMS messages received
on the Android phone to your server using a callback URL which you provide.

### Back Pressure

In order not to abuse the SMS API on Android, you can set a rate limit e.g. 3 messages per minute. Even if you
call the API to send messages to 100 people, it will only send the messages at a rate of 3 messages per minute.

### Message Expiration

Sometimes the phone doesn't get the push notification in time and can't send the SMS message. You can set a
timeout for which a message is valid, and if a message expires after the timeout elapses, you will be notified.

## Flows

### Sending an SMS Message

```mermaid
sequenceDiagram
User->>+SigmaMsg API: Call /v1/messages/send API
SigmaMsg API-->>+Push Queue: Schedule notification about new message
SigmaMsg API-->>-User: Respond with 202 (Accepted)
Push Queue-->>+SigmaMsg API: [Async] Send notification request
SigmaMsg API-->>-Android App: Send push notification about new message
Android App-->>SigmaMsg API: [Async] Fetch message
Android App-->>Android App: Send Message using Android SMS API
Android App-->>SigmaMsg API: [Async] Send result of sending SMS
Android App-->>SigmaMsg API: [Async] Send Delivery Report
```

## Self Host Setup - Docker

### 1. Setup Firebase

- The SigmaMsg application uses [firebase cloud messaging](https://firebase.google.com/docs/cloud-messaging) for sending push notifications to your Android phone to trigger an SMS message to be sent out.
  Visit the [firebase console](https://console.firebase.google.com/) and create a new project and follow the [steps here](https://firebase.google.com/docs/web/setup#register-app) to get your firebase web SDK config credentials.
  For example, a firebase project called `sigmamsg-docker` has this web SDK configuration

```js
const firebaseConfig = {
  apiKey: "AIzaSyAKqPvj51igvvNNcRtxxxxx",
  authDomain: "sigmamsg-docker.firebaseapp.com",
  projectId: "sigmamsg-docker",
  storageBucket: "sigmamsg-docker.appspot.com",
  messagingSenderId: "668063041624",
  appId: "1:668063041624:web:29b9e3b702796xxxx",
  measurementId: "G-18VRYL2xxxx",
};
```

- Enable `Email/Password` sign-in in the [Firebase console](https://console.firebase.google.com/u/0/), open the **Authentication** section. On the Sign in method tab, enable the `Email/password` sign-in method and click `Save`.
  - The firebase `email/password` sign-in method has [a bug](https://github.com/firebase/firebaseui-web/issues/1040) which prevents you from signing in. The work around right now is to [disable email enumeration protection](https://cloud.google.com/identity-platform/docs/admin/email-enumeration-protection#disable) on the firebase console.
- Generate your firebase service account credentials by following the [steps here](https://firebase.google.com/docs/admin/setup#initialize_the_sdk_in_non-google_environments) and save the credentials in a file called `firebase-credentials.json` we will use this file to authenticate with the firebase admin SDK.
- Generate your Android `google-services.json` file using [the instructions here](https://support.google.com/firebase/answer/7015592?hl=en#android&zippy=%2Cin-this-article) we will use it letter to configure the android app.

### 2. Setup SMTP Email service

The SigmaMsg application uses [SMTP](https://en.wikipedia.org/wiki/Simple_Mail_Transfer_Protocol) to send emails to users e.g. when your Android phone has been offline for a long period of time.
You can use a service like [mailtrap](https://mailtrap.io/) to create an SMTP server for development purposes.

### 3. Setup Cloudflare Turnstile

The message search route (`/v1/messages/search`) is protected by a [Cloudflare Turnstile](https://developers.cloudflare.com/turnstile/get-started/) captcha to prevent abuse. You need to set up a Turnstile widget for the search messages feature to work.

1. Go to the [Cloudflare dashboard](https://dash.cloudflare.com/) and navigate to **Turnstile**.
2. Add a new site and configure it for your self-hosted domain (e.g., `localhost` for local development).
3. Note down the **Site Key** and **Secret Key** — you will need them for the frontend and backend environment variables respectively.

### 4. Download the code

Clone the SigmaMsg repository

```bash
git clone https://github.com/anurag-cybersigmacs/httpsms.git
```

### 5. Setup the environment variables

- Copy the `.env.docker` file in the `web` directory into `.env`

```bash
cp web/.env.docker web/.env
```

- Update the environment variables in the `.env` file in the `web` directory with your firebase web SDK configuration in step 1 above

```dotenv
FIREBASE_API_KEY=
FIREBASE_AUTH_DOMAIN=
FIREBASE_PROJECT_ID=
FIREBASE_STORAGE_BUCKET=
FIREBASE_MESSAGING_SENDER_ID=
FIREBASE_APP_ID=
FIREBASE_MEASUREMENT_ID=

# Cloudflare Turnstile site key from step 3
CLOUDFLARE_TURNSTILE_SITE_KEY=
```

- Copy the `.env.docker` file in the `api` directory into `.env`

```bash
cp api/.env.docker api/.env
```

- Update the environment variables in the `.env` file in the `api` directory with your firebase service account credentials, SMTP server details, and Cloudflare Turnstile secret key.

```dotenv
# SMTP email server settings
SMTP_USERNAME=
SMTP_PASSWORD=
SMTP_HOST=
SMTP_PORT=

# Firebase service account credentials
FIREBASE_CREDENTIALS=

# This is the `projectId` from your firebase web config
GCP_PROJECT_ID=

# Cloudflare Turnstile secret key from step 3
CLOUDFLARE_TURNSTILE_SECRET_KEY=
```

- Don't bother about the `EVENTS_QUEUE_USER_API_KEY` and `EVENTS_QUEUE_USER_ID` settings. We will set that up later.

### 6. Build and Run

- Build and run the API, the web UI, database and cache using the `docker-compose.yml` file. It takes a while for build and download all the docker images.
  When it's finished, you'll be able to access the web UI at http://localhost:3000 and the API at http://localhost:8000

```bash
docker compose up --build
```

### 7. Create the System User

- The application uses the concept of a system user to process events asynchronously. You should manually create this user in `users` table in your database. Make sure you use the same `id` and `api_key` as the `EVENTS_QUEUE_USER_ID`, and `EVENTS_QUEUE_USER_API_KEY` in your `.env` file.

  ```SQL
  INSERT INTO users (id, api_key, email ) VALUES ('your-system-user-id', 'your-system-api-key', 'system@domain.com');
  ```

> [!IMPORTANT]
> Restart your API docker container after modifying `EVENTS_QUEUE_USER_ID`, and `EVENTS_QUEUE_USER_API_KEY` in your `.env` file so that the SigmaMsg API can pick up the changes.

### 8. Build the Android App.

- Before building the Android app in [Android Studio](https://developer.android.com/studio), you need to replace the `google-services.json` file in the `android/app` directory with the file which you got from step 1. You need to do this for the firebase FCM messages to work properly.
- Set the URL of your server in `android/gradle.properties` before you build, so the app talks to your own API.

## Integration Testing

The project includes end-to-end integration tests that validate the complete SMS send/receive lifecycle. Tests run the full stack (API, PostgreSQL, Redis) in Docker alongside a phone emulator that simulates an Android device.

📖 **Full documentation:** [`tests/README.md`](tests/README.md)

**Quick run:**

```bash
cd tests
bash generate-firebase-credentials.sh
export FIREBASE_CREDENTIALS=$(jq -c . firebase-credentials.json)
docker compose up -d --build --wait
docker compose wait seed && sleep 2
go test -v -timeout 120s ./...
docker compose down -v
```

Integration tests also run automatically in CI on every push/PR to `main`.

## License

This project is licensed under the GNU AFFERO GENERAL PUBLIC LICENSE Version 3 - see the [LICENSE](LICENSE) file for details.

SigmaMsg is based on the open-source httpSMS project by Ndole Studio and is distributed under the same license.
