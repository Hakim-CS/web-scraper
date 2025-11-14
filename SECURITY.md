# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| Latest  | :white_check_mark: |

## Reporting a Vulnerability

If you discover a security vulnerability, please do the following:

1. **DO NOT** open a public issue
2. Email the details to [your-email@example.com] (replace with your email)
3. Include:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if any)

We will respond as quickly as possible and work with you to resolve the issue.

## Security Best Practices for Users

1. **Never commit your `.env` file** - It contains sensitive credentials
2. **Keep your WhatsApp session database secure** - The `whatsapp-session.db` file contains authentication data
3. **Use environment variables** for all sensitive configuration
4. **Regularly update dependencies**: `go get -u ./...`
5. **Use strong, unique tokens** for Telegram bot
6. **Review permissions** given to your bots and applications
7. **Monitor your logs** for suspicious activity

## Dependencies

This project uses third-party dependencies. We recommend:
- Regularly running `go mod tidy` and `go get -u`
- Reviewing security advisories for Go packages
- Using tools like `govulncheck` to scan for vulnerabilities

## Contact

For security concerns, contact: [your-email@example.com]
