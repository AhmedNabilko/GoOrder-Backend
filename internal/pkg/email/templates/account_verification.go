package templates

const AccountVerificationEmailTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Password Reset</title>
</head>
<body style="font-family: Arial, sans-serif; background-color: #f4f4f4; padding: 20px;">
    <div style="max-width: 600px; margin: auto; background-color: #ffffff; padding: 20px; border-radius: 5px;">
        <h2 style="color: #333333;">Password Reset Request</h2>
        <p style="color: #555555;">Hello,</p>
        <p style="color: #555555;">We received a request to reset your password. This is your OTP code:</p>
        <h1 style="color: #007BFF; text-align: center;">{{OTP_CODE}}</h1>
        <p style="color: #555555;">Please use this code to reset your password. If you did not request a password reset, please ignore this email.</p>
        <p style="color: #555555;">Thank you,<br>Bsohula Team</p>
    </div>
</body>
</html>`

const AccountVerificationEmailSubject = "Bsohula Account Verification"
const PasswordResetEmailSubject = "Bsohula Password Reset Request"
