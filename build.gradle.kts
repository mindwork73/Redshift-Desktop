import org.jetbrains.compose.desktop.application.dsl.TargetFormat

plugins {
    kotlin("jvm") version "2.2.21"
    id("org.jetbrains.compose") version "1.9.3"
    id("org.jetbrains.kotlin.plugin.compose") version "2.2.21"
}

group = "com.redshift.desktop"
version = providers.gradleProperty("APP_VERSION").getOrElse("0.1.0")

repositories {
    mavenCentral()
    google()
    maven("https://maven.pkg.jetbrains.space/public/p/compose/dev")
}

dependencies {
    implementation(compose.desktop.currentOs)
    implementation(compose.ui)
    implementation(compose.foundation)
    implementation(compose.material3)
    implementation(compose.materialIconsExtended)

    implementation("com.squareup.okhttp3:okhttp:4.12.0")
    implementation("org.json:json:20240303")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-swing:1.10.2")
    implementation("net.java.dev.jna:jna:5.14.0")
    implementation("net.java.dev.jna:jna-platform:5.14.0")
}

kotlin {
    jvmToolchain(17)
}

compose.desktop {
    application {
        mainClass = "com.redshift.desktop.MainKt"

        nativeDistributions {
            targetFormats(TargetFormat.Msi, TargetFormat.Exe)
            packageName = "RedShift"
            packageVersion = version.toString()
            description = "RedShift - VPN-клиент RedPill Cloud"
            vendor = "RedPill Cloud"

            windows {
                console = false
                iconFile.set(project.file("src/main/resources/icons/redshift.ico"))
                upgradeUuid = "3f5b6f24-9dc2-4f3b-b5e3-6c8a1d2f4a7c"
            }
        }
    }
}
