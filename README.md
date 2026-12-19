# HIVE-X

Windows-hosted honeypot dashboard and protocol decoys, with WSL as the attacker.

## Start in Windows

After Python 3.12 is installed:

```powershell
cd C:\Users\ashwi\Documents\HIVE-X
.\start_hive.ps1
```

Open `http://localhost:8080`.

## Run from WSL

Configure WSL virtualization and install Ubuntu from an elevated PowerShell prompt:

```powershell
wsl --install --no-distribution
wsl --install -d Ubuntu
```

Restart Windows if prompted.

Find the Windows host address from WSL:

```bash
ip route | grep default | awk '{print $3}'
```

Run the controlled simulation:

```bash
cd /mnt/c/Users/ashwi/Documents/HIVE-X
bash attacks.sh <WINDOWS_HOST_IP>
```

## Decoy ports

| Service | Port |
|---|---:|
| SSH | 2222 |
| HTTP | 8081 |
| FTP | 2121 |
| SMB | 4455 |
| MySQL | 3307 |
| Redis | 6380 |

The lab is fake-only. Do not expose these ports beyond an isolated host or lab network.
