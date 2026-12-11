### Added

- Report subscription offer metadata (`core.TransactionOffer`, `core.OfferType`) on `core.Transaction.Offer` and expose auto-renewable subscription renewal state via `cx.SubscriptionStatus` (`core.SubscriptionStatus`, `core.RenewalState`) across StoreKit 2, Android's `NsgoBillingBridge`, and `nsgotest` (`nsgotest.Entitlements`, `nsgotest.SubscriptionStatuses`) (#4161).

### Fixed

- Document that unverified transactions pass through `CurrentEntitlements`, `Purchase` and `OnPurchaseUpdate` with `Verified == false` so on-device unlocking checks `Verified`, stop hard-coding `.verified(true)` in the Android `PlayBillingBridge` sample, and allow testing unverified entitlements in `nsgotest` (#4162).
