# Deploying SSH Portfolio to VPS

This guide will help you deploy your interactive SSH portfolio to a VPS (Virtual Private Server) so others can connect to it over the internet.

## Prerequisites

- A VPS with Ubuntu/Debian (DigitalOcean, AWS EC2, Linode, Vultr, etc.)
- Root or sudo access to the VPS
- Basic knowledge of SSH and Linux commands
- Go 1.20+ installed on your VPS

## Step 1: Set Up Your VPS

### 1.1 Connect to Your VPS
```bash
ssh root@your-vps-ip
# or
ssh your-username@your-vps-ip
```

### 1.2 Update System Packages
```bash
sudo apt update && sudo apt upgrade -y
```

### 1.3 Install Go
```bash
# Download Go (check for latest version at https://go.dev/dl/)
cd /tmp
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz

# Extract and install
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz

# Add to PATH
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Verify installation
go version
```

## Step 2: Deploy Your Portfolio

### 2.1 Clone or Upload Your Repository
```bash
# Option 1: Clone from GitHub
git clone https://github.com/yourusername/terminal-portfolio.git
cd terminal-portfolio

# Option 2: Upload files using SCP from your local machine
# Run this from your local terminal:
# scp -r /path/to/terminal-portfolio root@your-vps-ip:/root/
```

### 2.2 Install Dependencies
```bash
cd terminal-portfolio
go mod tidy
```

### 2.3 Test Run
```bash
go run main.go
# Should see: "SSH Portfolio running on port 2222. Connect via: ssh localhost -p 2222"
# Press Ctrl+C to stop
```

## Step 3: Build the Binary

### 3.1 Build for Production
```bash
# Build optimized binary
go build -o ssh-portfolio main.go

# Make it executable
chmod +x ssh-portfolio

# Test the binary
./ssh-portfolio
# Press Ctrl+C to stop
```

## Step 4: Set Up as a System Service

### 4.1 Create Systemd Service File
```bash
sudo nano /etc/systemd/system/ssh-portfolio.service
```

### 4.2 Add Service Configuration
```ini
[Unit]
Description=SSH Portfolio Server
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/root/terminal-portfolio
ExecStart=/root/terminal-portfolio/ssh-portfolio
Restart=always
RestartSec=10

# Optional: Logging
StandardOutput=append:/var/log/ssh-portfolio.log
StandardError=append:/var/log/ssh-portfolio-error.log

[Install]
WantedBy=multi-user.target
```

**Note**: Adjust `User` and `WorkingDirectory` paths according to your setup.

### 4.3 Enable and Start Service
```bash
# Reload systemd
sudo systemctl daemon-reload

# Enable service to start on boot
sudo systemctl enable ssh-portfolio

# Start the service
sudo systemctl start ssh-portfolio

# Check status
sudo systemctl status ssh-portfolio
```

### 4.4 Useful Service Commands
```bash
# Stop service
sudo systemctl stop ssh-portfolio

# Restart service
sudo systemctl restart ssh-portfolio

# View logs
sudo journalctl -u ssh-portfolio -f

# View custom logs (if configured)
tail -f /var/log/ssh-portfolio.log
```

## Step 5: Configure Firewall

### 5.1 Allow Port 2222
```bash
# Using UFW (Ubuntu)
sudo ufw allow 2222/tcp
sudo ufw status

# Using firewalld (CentOS/RHEL)
sudo firewall-cmd --permanent --add-port=2222/tcp
sudo firewall-cmd --reload
```

### 5.2 Cloud Provider Firewall
Don't forget to also allow port 2222 in your cloud provider's firewall/security group:

- **AWS**: Security Groups → Add inbound rule for port 2222
- **DigitalOcean**: Networking → Firewalls → Add rule for port 2222
- **Google Cloud**: VPC Firewall Rules → Create rule for port 2222

## Step 6: Connect to Your Portfolio

From any computer:
```bash
ssh your-vps-ip -p 2222
# or with custom domain:
ssh portfolio.yourdomain.com -p 2222
```

## Optional: Custom Domain Setup

### Option 1: DNS A Record (Standard SSH Port)
If you want to use: `ssh portfolio.yourdomain.com`

1. Add A record in your DNS:
   ```
   portfolio  A  your-vps-ip
   ```

2. Change port to 22 in `main.go`:
   ```go
   wish.WithAddress(":22"),  // instead of :2222
   ```

3. **Warning**: Port 22 might conflict with your VPS SSH. See Option 2.

### Option 2: Keep Custom Port
Keep using port 2222 and connect with:
```bash
ssh portfolio.yourdomain.com -p 2222
```

### Option 3: SSH Config Alias
Add to your local `~/.ssh/config`:
```
Host portfolio
    HostName your-vps-ip
    Port 2222
    User nobody
```

Then connect with:
```bash
ssh portfolio
```

## Security Best Practices

### 1. Run as Non-Root User
```bash
# Create dedicated user
sudo useradd -r -s /bin/false sshportfolio

# Move files and change ownership
sudo mkdir -p /opt/ssh-portfolio
sudo cp -r /root/terminal-portfolio/* /opt/ssh-portfolio/
sudo chown -R sshportfolio:sshportfolio /opt/ssh-portfolio

# Update service file
sudo nano /etc/systemd/system/ssh-portfolio.service
# Change User=root to User=sshportfolio
# Change WorkingDirectory and ExecStart paths to /opt/ssh-portfolio

# Restart service
sudo systemctl daemon-reload
sudo systemctl restart ssh-portfolio
```

### 2. Rate Limiting (Optional)
Protect against connection spam:
```bash
sudo apt install fail2ban
sudo nano /etc/fail2ban/jail.local
```

Add:
```ini
[ssh-portfolio]
enabled = true
port = 2222
filter = sshd
logpath = /var/log/ssh-portfolio.log
maxretry = 5
bantime = 3600
```

### 3. Monitoring
```bash
# Check active connections
netstat -tnpa | grep :2222

# Monitor logs
tail -f /var/log/ssh-portfolio.log
```

## Updating Your Portfolio

### Method 1: Git Pull
```bash
cd /root/terminal-portfolio  # or /opt/ssh-portfolio
git pull origin main
go build -o ssh-portfolio main.go
sudo systemctl restart ssh-portfolio
```

### Method 2: Upload New Binary
```bash
# From local machine:
go build -o ssh-portfolio main.go
scp ssh-portfolio root@your-vps-ip:/root/terminal-portfolio/

# On VPS:
sudo systemctl restart ssh-portfolio
```

## Troubleshooting

### Port Already in Use
```bash
# Check what's using port 2222
sudo lsof -i :2222

# Kill the process
sudo kill -9 <PID>

# Or change port in main.go
wish.WithAddress(":2223"),  // Use different port
```

### Service Won't Start
```bash
# Check logs
sudo journalctl -u ssh-portfolio -n 50

# Test binary manually
cd /root/terminal-portfolio
./ssh-portfolio
# Look for error messages
```

### Connection Timeout
- Check firewall rules (VPS and cloud provider)
- Verify service is running: `sudo systemctl status ssh-portfolio`
- Test locally first: `ssh localhost -p 2222` (from VPS)

### Permission Denied
```bash
# Fix binary permissions
chmod +x ssh-portfolio

# Fix directory permissions
sudo chown -R root:root /root/terminal-portfolio
```

## Performance Tips

### For High Traffic
```bash
# Increase file descriptors
sudo nano /etc/security/limits.conf
# Add:
* soft nofile 65536
* hard nofile 65536

# Restart service
sudo systemctl restart ssh-portfolio
```

### Resource Monitoring
```bash
# CPU and Memory usage
htop

# Specific to your app
ps aux | grep ssh-portfolio
```

## Cost Estimates

**VPS Providers:**
- DigitalOcean: $4-6/month (basic droplet)
- Vultr: $3.50-6/month
- AWS Lightsail: $3.50-5/month
- Linode: $5/month

**Requirements:**
- 512MB RAM (minimum)
- 1 CPU core
- 10GB storage

## Quick Setup Script

Save this as `setup.sh`:

```bash
#!/bin/bash

# Install Go
cd /tmp
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Clone repo (update with your repo)
git clone https://github.com/yourusername/terminal-portfolio.git
cd terminal-portfolio

# Build
go mod tidy
go build -o ssh-portfolio main.go
chmod +x ssh-portfolio

# Create service
sudo tee /etc/systemd/system/ssh-portfolio.service > /dev/null <<EOF
[Unit]
Description=SSH Portfolio Server
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=$(pwd)
ExecStart=$(pwd)/ssh-portfolio
Restart=always

[Install]
WantedBy=multi-user.target
EOF

# Start service
sudo systemctl daemon-reload
sudo systemctl enable ssh-portfolio
sudo systemctl start ssh-portfolio

# Configure firewall
sudo ufw allow 2222/tcp

echo "Setup complete! Connect with: ssh $(hostname -I | awk '{print $1}') -p 2222"
```

Run with:
```bash
chmod +x setup.sh
./setup.sh
```

## Support

If you encounter issues:
1. Check logs: `sudo journalctl -u ssh-portfolio -f`
2. Test locally: `ssh localhost -p 2222`
3. Verify firewall: `sudo ufw status`
4. Check service: `sudo systemctl status ssh-portfolio`

## Share Your Portfolio

Once deployed, share your portfolio:
```
Connect to my interactive portfolio:
ssh your-vps-ip -p 2222

or

ssh portfolio.yourdomain.com -p 2222
```

Add it to your:
- GitHub README
- LinkedIn profile
- Twitter/X bio
- Personal website
- Resume

---

**Made with ❤️ using Go, Bubble Tea, and Wish**
