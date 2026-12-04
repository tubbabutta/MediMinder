plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "com.mediminder.app"
    compileSdk = 35

    defaultConfig {
        applicationId = "com.mediminder.app"
        minSdk = 29
        targetSdk = 35
        versionCode = 2
        versionName = "0.2.0"
        // Override per build type. Release must be HTTPS.
        buildConfigField("String", "API_BASE_URL", "\"https://api.example.com\"")
        buildConfigField("boolean", "SKIP_LOGIN_UI", "false")
        buildConfigField("String", "DEBUG_BOOTSTRAP_EMAIL", "\"\"")
        buildConfigField("String", "DEBUG_BOOTSTRAP_PASSWORD", "\"\"")
        manifestPlaceholders["usesCleartextTraffic"] = "false"
    }

    buildTypes {
        debug {
            // Emulator → host machine. For a USB Pixel use `adb reverse tcp:8080 tcp:8080`
            // and switch this to "http://127.0.0.1:8080".
            buildConfigField("String", "API_BASE_URL", "\"http://10.0.2.2:8080\"")
            // Matches local .env.example bootstrap. Never shown in UI; debug-only.
            buildConfigField("boolean", "SKIP_LOGIN_UI", "true")
            buildConfigField("String", "DEBUG_BOOTSTRAP_EMAIL", "\"patient@example.com\"")
            buildConfigField("String", "DEBUG_BOOTSTRAP_PASSWORD", "\"change-me-now\"")
            manifestPlaceholders["usesCleartextTraffic"] = "true"
        }
        release {
            isMinifyEnabled = false
            buildConfigField("String", "API_BASE_URL", "\"https://api.example.com\"")
            buildConfigField("boolean", "SKIP_LOGIN_UI", "false")
            buildConfigField("String", "DEBUG_BOOTSTRAP_EMAIL", "\"\"")
            buildConfigField("String", "DEBUG_BOOTSTRAP_PASSWORD", "\"\"")
            manifestPlaceholders["usesCleartextTraffic"] = "false"
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
        }
    }

    buildFeatures {
        viewBinding = true
        buildConfig = true
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions {
        jvmTarget = "17"
    }
}

dependencies {
    implementation("androidx.core:core-ktx:1.15.0")
    implementation("androidx.appcompat:appcompat:1.7.0")
    implementation("com.google.android.material:material:1.12.0")
    implementation("androidx.constraintlayout:constraintlayout:2.2.0")
    implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.8.7")
    implementation("androidx.activity:activity-ktx:1.9.3")
    implementation("androidx.exifinterface:exifinterface:1.3.7")
    implementation("androidx.security:security-crypto:1.0.0")
    implementation("com.squareup.okhttp3:okhttp:4.12.0")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.9.0")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-play-services:1.9.0")
    // On-device prescription label OCR (Latin script).
    implementation("com.google.mlkit:text-recognition:16.0.1")

    testImplementation("junit:junit:4.13.2")
}
