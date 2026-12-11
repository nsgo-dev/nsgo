plugins {
    id("com.android.application") version "8.13.2"
}

android {
    namespace = "dev.nsgo.bench.recyclerview"
    compileSdk = 35
    defaultConfig {
        applicationId = "dev.nsgo.bench.recyclerview"
        minSdk = 28
        targetSdk = 35
        versionCode = 1
        versionName = "0.1.0"
    }
    buildTypes {
        release {
            // A release build as an app ships it, signed with the debug key so it installs without a keystore.
            isMinifyEnabled = true
            signingConfig = signingConfigs.getByName("debug")
        }
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

dependencies {
    implementation("androidx.recyclerview:recyclerview:1.4.0")
}
