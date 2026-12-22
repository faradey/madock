# MFTF: Magento's browser tests

The Magento Functional Testing Framework drives a real browser through the shop and the admin. madock adds what it needs, a Chrome in a container of its
own, and the command to run it.

**You need** a [Magento 2](magento.md) project that opens in the browser, and an admin user.

## 1. Turn it on

```bash
madock service:enable mftf
```

## 2. Describe the shop

Two files in `dev/tests/acceptance/`. The first is `.env`:

```
MAGENTO_BASE_URL=https://my.site.test/
MAGENTO_BACKEND_NAME=admin
MAGENTO_ADMIN_USERNAME=admin
SELENIUM_CLOSE_ALL_SESSIONS=true
BROWSER=chrome
MODULE_ALLOWLIST=Magento_Framework,ConfigurableProductWishlist,ConfigurableProductCatalogSearch
WAIT_TIMEOUT=60
BROWSER_LOG_BLOCKLIST=other
ELASTICSEARCH_VERSION=7
MAGENTO_ADMIN_PASSWORD=admin123
SELENIUM_HOST=selenium
SELENIUM_PORT=4444
SELENIUM_PROTOCOL=http
SELENIUM_PATH=/
```

`SELENIUM_HOST=selenium` is the browser's container; the address, the backend name and the login are your shop's.

The second is `.credentials`. These two are required, add others as your tests need them:

```
magento/tfa/OTP_SHARED_SECRET=MFZWIZTHNBVGW3D2
magento/MAGENTO_ADMIN_PASSWORD=admin123
```

Then let madock prepare Magento for the tests:

```bash
madock mftf:init
```

## 3. Generate and run

```bash
madock mftf generate:tests
madock mftf run:test AdminLoginSuccessfulTest StorefrontPersistedCustomerLoginTest -r
madock mftf run:group product -r
```

To watch the browser while a test runs, open:

```
https://my.site.test/mftf-selenium/?autoconnect=1&resize=scale&password=secret
```

---

**Back:** [Store scopes](store_scopes.md) · **Next:** [Daily workflow](workflow.md)

**Related:** [Magento 2](magento.md) · [Commands](commands.md#mftf) · [All pages](README.md)
