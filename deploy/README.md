# Deployment Templates

Production-ready service templates for running **Topos Hub** (`topos`) and **Topos Station** (`toposd`) automatically at boot on Linux, macOS, and Windows.

---

## Linux (`systemd`)

### Hub (`topos-hub.service`)

```bash
sudo install -m 0755 bin/topos-linux-amd64 /usr/local/bin/topos
sudo mkdir -p /etc/topos /var/lib/topos
sudo tee /etc/topos/hub.env >/dev/null <<'EOF'
TOPOS_TOKEN=replace-with-openssl-rand-hex-24
# Optional ntfy alerts:
# TOPOS_NTFY_URL=https://ntfy.example.com/alerts
# TOPOS_NTFY_TOKEN=tk_...
EOF
sudo chmod 600 /etc/topos/hub.env

# Edit --listen, --ui-trust-cidrs, and --approval-nodes to match your private mesh
sudo cp deploy/systemd/topos-hub.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now topos-hub
```

### Station (`toposd.service`)

```bash
sudo install -m 0755 bin/toposd-linux-amd64 /usr/local/bin/toposd
sudo tee /etc/topos/station.env >/dev/null <<'EOF'
TOPOS_TOKEN=replace-with-same-token
TOPOS_MESH_PREFIX=10.100.0.
EOF
sudo chmod 600 /etc/topos/station.env

sudo cp deploy/systemd/toposd.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now toposd
```

---

## macOS (`launchd` LaunchAgent)

```bash
install -m 0755 bin/toposd-darwin-arm64 /usr/local/bin/toposd
cp deploy/launchd/com.topos.station.plist ~/Library/LaunchAgents/
# Edit --hub, --name, and TOPOS_TOKEN inside ~/Library/LaunchAgents/com.topos.station.plist

launchctl bootstrap "gui/$(id -u)" ~/Library/LaunchAgents/com.topos.station.plist
launchctl kickstart -k "gui/$(id -u)/com.topos.station"
```

---

## Windows (Scheduled Task)

Copy `toposd-windows-amd64.exe` to `%LOCALAPPDATA%\topos\toposd.exe`, then run in PowerShell:

```powershell
.\deploy\windows\install-task.ps1 `
  -HubUrl "ws://10.100.0.1:9400/ws/station" `
  -Token "replace-with-same-token" `
  -NodeName "gpu-rig"
```
