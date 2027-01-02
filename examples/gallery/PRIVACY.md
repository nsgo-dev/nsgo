# NSGo Gallery Privacy Policy

Effective January 2, 2027

NSGo Gallery (`dev.nsgo.gallery`) is an open-source showcase app for the NSGo native UI framework, maintained by YLDM Co., Ltd.

## On iPhone and iPad

Starting with version 1.0.0 (build 5), Gallery does not send usage analytics. When you open Gallery after upgrading, it removes the local analytics identifier used by earlier builds. Gallery saves your preferences and recently viewed demos on your device. You can clear the recent list in Settings.

You can explore the catalog without an account. The Sign in with Apple example demonstrates the system sign-in prompt. It does not create a Gallery account.

## On Android

Starting with version 1.0.0 (build 9), Gallery does not report usage or require an account. It deletes any earlier analytics identifier on launch. Preferences, recent demos, notes saved in the storage example and WebView data stay on your device. Clear recent demos in Settings. Clear app storage in Android settings or uninstall Gallery to delete its local data. Files you export or share remain with the destination you choose.

The location example displays coordinates on your device while the app is in use. It does not request background location. The photo, microphone, motion, notification and biometric examples use system features at your request. Gallery does not upload your photos, recordings, coordinates, motion samples or biometric data. The system handles biometric verification and returns the result to the demo. You can revoke permissions in Android settings.

The network demo can request sample posts from JSONPlaceholder. The embedded documentation loads static pages from nsgo.dev without running website scripts. The cookie demo can set a one-hour sample cookie for nsgo.dev. Online examples use HTTPS. Requests expose network information such as your IP address and the requested resource to the provider for delivery. Those providers and your device's speech service may process and retain requests according to their own policies. You can use the local controls without running these demos.

## Network requests and system features

Some examples load sample images from Picsum, W3C or GitHub, or a sample video from MDN. These providers receive network requests, including your IP address, when the app loads their content. Links to documentation and source code open external sites with their own privacy policies.

The System examples let you try features such as the camera, microphone, speech recognition and location. You choose which examples to run and can change permissions in the system settings. Gallery does not send the results to our servers. System services such as speech recognition may process data according to your device settings and Apple's privacy practices. If you share content, the destination you choose receives it.

## Other platforms and earlier builds

Where usage reporting is available, Gallery sends page views and session activity to our Umami server at `umami.oneo.me` by default. This helps us understand which demos people use. Native builds with analytics use a random local identifier. We do not link that identifier to a name, an Apple Account, an email address or a device hardware identifier, or use it for advertising or cross-app tracking. You can turn reporting off in Settings on builds that include it.

## Contact

If you have questions about this privacy policy or NSGo Gallery, contact us at:

- Email: admin@nsgo.dev
- Source code & issue tracker: https://github.com/nsgo-dev/nsgo
