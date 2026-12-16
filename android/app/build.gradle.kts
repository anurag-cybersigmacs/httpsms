import java.util.Properties

plugins {
    id("com.android.application")
    id("com.google.gms.google-services")
    id("io.sentry.android.gradle") version "6.14.0"
    id("org.jetbrains.kotlin.plugin.compose")
}

val gitHash = providers.exec {
    commandLine("git", "rev-parse", "--short", "HEAD")
}.standardOutput.asText.map { it.trim() }

// The commit count only goes up, so every new build can be installed over the previous one.
val gitCommitCount = providers.exec {
    commandLine("git", "rev-list", "--count", "HEAD")
}.standardOutput.asText.map { it.trim() }

// Self-hosting settings, set in gradle.properties or with -P on the command line.
// The defaults point at the SigmaMsg server.
val httpsmsServerUrl = providers.gradleProperty("httpsms.serverUrl").getOrElse("https://sms.cybersigmacs.com").trimEnd('/')
val httpsmsWebUrl = providers.gradleProperty("httpsms.webUrl").getOrElse("https://sms.cybersigmacs.com").trimEnd('/')
// Crash reports and debug logs are only sent when you set your own Sentry DSN or Axiom token.
val sentryDsn = providers.gradleProperty("httpsms.sentryDsn").getOrElse("").trim()
val axiomToken = providers.gradleProperty("httpsms.axiomToken").getOrElse("").trim()
val axiomDataset = providers.gradleProperty("httpsms.axiomDataset").getOrElse("production").trim()

fun javaString(value: String) = "\"" + value.replace("\\", "\\\\").replace("\"", "\\\"") + "\""

// Release signing is read from android/keystore.properties (never committed). Without it the
// release APK is left unsigned.
val keystoreProperties = Properties().apply {
    val file = rootProject.file("keystore.properties")
    if (file.exists()) {
        file.inputStream().use { load(it) }
    }
}

android {
    compileSdk = 37

    defaultConfig {
        applicationId = "com.httpsms"
        minSdk = 28
        targetSdk = 37
        versionCode = gitCommitCount.getOrElse("1").toIntOrNull() ?: 1
        versionName = gitHash.getOrElse("unknown")
        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"

        resValue("string", "default_server_url", httpsmsServerUrl)
        resValue("string", "login_server_url_hint", "e.g $httpsmsServerUrl")
        buildConfigField("String", "WEB_URL", javaString(httpsmsWebUrl))
        buildConfigField("String", "AXIOM_TOKEN", javaString(axiomToken))
        buildConfigField("String", "AXIOM_DATASET", javaString(axiomDataset))
        manifestPlaceholders["sentryDsn"] = sentryDsn
        manifestPlaceholders["sentryEnabled"] = sentryDsn.isNotEmpty().toString()
    }

    signingConfigs {
        if (keystoreProperties.isNotEmpty()) {
            create("release") {
                storeFile = file(keystoreProperties.getProperty("storeFile"))
                storePassword = keystoreProperties.getProperty("storePassword")
                keyAlias = keystoreProperties.getProperty("keyAlias")
                keyPassword = keystoreProperties.getProperty("keyPassword")
            }
        }
    }

    buildTypes {
        getByName("debug") {
            manifestPlaceholders["sentryEnvironment"] = "development"
        }
        getByName("release") {
            manifestPlaceholders["sentryEnvironment"] = "production"
            isMinifyEnabled = false
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
            if (keystoreProperties.isNotEmpty()) {
                signingConfig = signingConfigs.getByName("release")
            }
        }
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_1_8
        targetCompatibility = JavaVersion.VERSION_1_8
    }
    namespace = "com.httpsms"

    buildFeatures {
        buildConfig = true
        compose = true
    }
}

// The plugin still provides the Sentry SDK, but nothing is sent to Sentry unless httpsms.sentryDsn is set.
sentry {
    telemetry.set(false)
    includeDependenciesReport.set(false)
    autoUploadProguardMapping.set(false)
    tracingInstrumentation {
        enabled.set(false)
    }
}

dependencies {
    val composeBom = platform("androidx.compose:compose-bom:2026.06.01")
    implementation(composeBom)
    androidTestImplementation(composeBom)

    implementation("androidx.compose.ui:ui")
    implementation("androidx.compose.ui:ui-graphics")
    implementation("androidx.compose.ui:ui-tooling-preview")
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.material:material-icons-extended")
    implementation("androidx.activity:activity-compose:1.13.0")
    implementation("androidx.lifecycle:lifecycle-viewmodel-compose:2.11.0")

    implementation(platform("com.google.firebase:firebase-bom:34.16.0"))
    implementation("com.journeyapps:zxing-android-embedded:4.3.0")
    implementation("com.google.firebase:firebase-analytics")
    implementation("com.google.firebase:firebase-messaging")
    implementation("com.squareup.okhttp3:okhttp:5.4.0")
    implementation("com.jakewharton.timber:timber:5.0.1")
    implementation("androidx.preference:preference-ktx:1.2.1")
    implementation("androidx.work:work-runtime-ktx:2.11.2")
    implementation("androidx.core:core-ktx:1.19.0")
    implementation("androidx.cardview:cardview:1.0.0")
    implementation("com.beust:klaxon:5.6")
    implementation("androidx.appcompat:appcompat:1.7.1")
    implementation("org.apache.commons:commons-text:1.15.0")
    implementation("com.google.android.material:material:1.14.0")
    implementation("androidx.constraintlayout:constraintlayout:2.2.1")
    implementation("com.googlecode.libphonenumber:libphonenumber:9.0.34")
    implementation("com.klinkerapps:android-smsmms:5.2.6")
    testImplementation("junit:junit:4.13.2")
    androidTestImplementation("androidx.test.ext:junit:1.3.0")
    androidTestImplementation("androidx.test.espresso:espresso-core:3.7.0")
}
