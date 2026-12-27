# Security

## Reporting a problem

Please **don't open a public issue** for a security problem. Instead, use GitHub's private
reporting: the **Security** tab of this repository › **Report a vulnerability**. Say what you
found, how to make it happen, and which version (in the gear, near the bottom).

You'll get an answer as soon as possible. This is a small volunteer project, so please allow a few
days. Once a fix is released, you're welcome to write about what you found, and you'll be thanked in
the release notes unless you'd rather not be.

## Supported versions

Only the newest release gets fixes. Terra Nova tells you when there's a new one.

## How Terra Nova protects things

- **The window** is a page served by Terra Nova itself. It answers only on this computer (127.0.0.1) and
  only to its own window, which gets in with a key that works once. Requests from other web pages are refused.
- **What a planet opens** is only ever a file you chose in Windows, an app from the list Terra Nova made, or
  an ordinary web address. The page itself can't name a program to run.
- **Websites you add** open in your own browser. Terra Nova asks each one once for its name and icon, so the
  website sees a request from your PC, as it would if you visited it.
- **Updates** come from this project's releases. Terra Nova only installs a program whose signature and
  checksum match the key built into it, and goes back to the old version if the new one doesn't start.
- **Nothing else is sent anywhere.** Terra Nova has no accounts and collects nothing. Your planets, time and
  writing are kept on your PC, in `%AppData%\TerraNova`.
