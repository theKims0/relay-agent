# Relay Agent

Relay Agent adalah program ringan yang berfungsi sebagai jembatan (tunnel/proxy) berkecepatan tinggi antara layanan lokal Anda (localhost) dan internet publik melalui Relay Server. Dengan menggunakan koneksi WebSocket yang *persistent*, agen ini memungkinkan server lokal Anda untuk diakses dari mana saja tanpa perlu mengonfigurasi *port forwarding* atau IP publik.

## 🌟 Fitur Utama

- **Cepat & Ringan:** Ditulis menggunakan Go (Golang) dengan pemrosesan *request* secara paralel (*concurrent*).
- **Auto-Reconnect:** Otomatis mencoba menyambung ulang jika koneksi internet atau server terputus.
- **Konfigurasi Fleksibel:** Mendukung interaktif wizard, file `relay.json`, *environment variables*, hingga CLI flags.
- **Native SDK:** Tersedia SDK (Go, Java, Node.js, Python) bagi Anda yang ingin menanamkan (embed) agen langsung ke dalam kode aplikasi Anda tanpa perlu menjalankan program terpisah.
- **Cross-Platform:** Berjalan dengan mulus di macOS, Linux, dan Windows.

---

## 📥 Download (Distribusi Binary)

Jika Anda tidak ingin melakukan kompilasi sendiri, Anda dapat mengunduh langsung hasil *build* (binary) yang sudah disiapkan untuk berbagai sistem operasi (tersedia di dalam folder `dist/` atau halaman Rilis Github). 

Pilih file yang sesuai dengan sistem operasi Anda dengan mengklik tautan di bawah ini:

| Sistem Operasi | Arsitektur | File Download |
|---|---|---|
| 🍏 **macOS** | Apple Silicon (M1/M2/M3) | [⬇️ relay-agent-darwin-arm64](https://github.com/theKims0/relay-agent/raw/main/dist/relay-agent-darwin-arm64) |
| 🍏 **macOS** | Intel | [⬇️ relay-agent-darwin-amd64](https://github.com/theKims0/relay-agent/raw/main/dist/relay-agent-darwin-amd64) |
| 🐧 **Linux** | 64-bit (x86_64) | [⬇️ relay-agent-linux-amd64](https://github.com/theKims0/relay-agent/raw/main/dist/relay-agent-linux-amd64) |
| 🐧 **Linux** | ARM 64-bit (Server) | [⬇️ relay-agent-linux-arm64](https://github.com/theKims0/relay-agent/raw/main/dist/relay-agent-linux-arm64) |
| 🪟 **Windows** | 64-bit (x64) | [⬇️ relay-agent-windows-amd64.exe](https://github.com/theKims0/relay-agent/raw/main/dist/relay-agent-windows-amd64.exe) |

*(Catatan: Sesuaikan tautan download di atas jika proyek ini diunggah ke GitHub Releases)*

---

## 🚀 Cara Penggunaan (Standalone)

### 1. Mode Interaktif (Wizard)
Cara paling mudah untuk pemula. Cukup jalankan aplikasinya di terminal, dan agen akan memandu Anda untuk melakukan konfigurasi pertama kali.

```bash
# macOS / Linux
./relay-agent

# Windows
relay-agent-windows-amd64.exe
```
Hasil konfigurasi otomatis disimpan ke dalam file `relay.json`.

### 2. Menggunakan CLI Flags
Anda bisa menjalankan agen dengan menyuntikkan parameter secara langsung:

```bash
./relay-agent \
  --projectId="uuid-project-anda" \
  --serverUrl="wss://relay.abdul.space" \
  --targetUrl="http://localhost:8080"
```

### 3. Menggunakan Environment Variables
Sangat cocok untuk lingkungan Docker atau CI/CD:

```bash
export RELAY_PROJECT_ID="uuid-project-anda"
export RELAY_SERVER_URL="wss://relay.abdul.space"
export RELAY_TARGET_URL="http://localhost:8080"
./relay-agent
```

---

## 🛠️ Integrasi SDK (Pilihan Lanjutan)

Jika Anda tidak ingin menjalankan `relay-agent` sebagai program terpisah, Anda bisa memasukkannya langsung ke dalam kode aplikasi buatan Anda! Kami menyediakan *Native SDK* di folder `sdk/` untuk beberapa bahasa pemrograman:

- **Go:** `sdk/go/relay_agent.go`
- **Java:** `sdk/java/RelayAgent.java`
- **Node.js:** (di dalam folder `sdk/nodejs/`)
- **Python:** (di dalam folder `sdk/python/`)

Contoh penggunaan untuk aplikasi **Go**:
```go
import "github.com/theKims0/relay-agent/sdk/go"

func main() {
    // Jalankan agen di background (non-blocking)
    go relay.Start() 
    
    // Server web utama Anda
    router.Run(":8080")
}
```

---

## 🏗️ Cara Build Manual (Kompilasi)

Jika Anda ingin melakukan kompilasi atau modifikasi sendiri dari *source code*, pastikan Anda sudah menginstal **Go**.

Cukup jalankan skrip build otomatis yang kami sediakan:

```bash
chmod +x build-all.sh
./build-all.sh
```

Skrip ini akan melakukan *cross-compilation* dan menghasilkan 5 file *executable* siap pakai di dalam folder `dist/`.

---

**Relay Agent** - *Bringing your local apps to the world.*
