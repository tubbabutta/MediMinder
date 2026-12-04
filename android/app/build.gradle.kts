plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

fun escapeBuildConfigString(value: String): String =
    value.replace("\\", "\\\\").replace("\"", "\\\"").replace("\n", "\\n").replace("\r", "")

fun readEnvValue(envFile: java.io.File, key: String): String {
    if (!envFile.isFile) return ""
    envFile.readLines().forEach { raw ->
        val line = raw.trim()
        if (line.isEmpty() || line.startsWith("#")) return@forEach
        val idx = line.indexOf('=')
        if (idx <= 0) return@forEach
        if (line.substring(0, idx).trim() == key) {
            return line.substring(idx + 1).trim().trim('"')
        }
    }
    return ""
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
        buildConfigField("String", "INSTALL_API_TOKEN", "\"\"")
        manifestPlaceholders["usesCleartextTraffic"] = "false"
    }

    buildTypes {
        debug {
            // Magrathea Tailscale MediMinder API only (compose :8080). HTTPS when available via -PapiBaseUrl.
            val apiBaseUrl = (project.findProperty("apiBaseUrl") as String?)
                ?: "http://magrathea.tail84381b.ts.net:8080"
            buildConfigField("String", "API_BASE_URL", "\"$apiBaseUrl\"")
            val envFile = rootProject.file("../.env")
            val bootstrapEmail = readEnvValue(envFile, "BOOTSTRAP_EMAIL")
                .ifBlank { "patient@example.com" }
            val bootstrapPassword = readEnvValue(envFile, "BOOTSTRAP_PASSWORD")
                .ifBlank { "change-me-now" }
            val installToken = readEnvValue(envFile, "INSTALL_API_TOKEN")
            buildConfigField("boolean", "SKIP_LOGIN_UI", "true")
            buildConfigField(
                "String",
                "DEBUG_BOOTSTRAP_EMAIL",
                "\"${escapeBuildConfigString(bootstrapEmail)}\""
            )
            buildConfigField(
                "String",
                "DEBUG_BOOTSTRAP_PASSWORD",
                "\"${escapeBuildConfigString(bootstrapPassword)}\""
            )
            buildConfigField(
                "String",
                "INSTALL_API_TOKEN",
                "\"${escapeBuildConfigString(installToken)}\""
            )
            logger.lifecycle(
                "debug magrathea: api={} install_token_set={} env_file={}",
                apiBaseUrl,
                installToken.isNotBlank(),
                envFile.isFile
            )
            manifestPlaceholders["usesCleartextTraffic"] = "true"
        }
        release {
            isMinifyEnabled = false
            buildConfigField("String", "API_BASE_URL", "\"https://api.example.com\"")
            buildConfigField("boolean", "SKIP_LOGIN_UI", "false")
            buildConfigField("String", "DEBUG_BOOTSTRAP_EMAIL", "\"\"")
            buildConfigField("String", "DEBUG_BOOTSTRAP_PASSWORD", "\"\"")
            buildConfigField("String", "INSTALL_API_TOKEN", "\"\"")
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
    implementation("androidx.security:security-crypto:1.1.0-alpha06")
    implementation("com.squareup.okhttp3:okhttp:4.12.0")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.9.0")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-play-services:1.9.0")
    // On-device prescription label OCR (Latin script).
    implementation("com.google.mlkit:text-recognition:16.0.1")

    testImplementation("junit:junit:4.13.2")
}
