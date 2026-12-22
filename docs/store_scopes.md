# Magento: several websites and stores

One Magento can serve several websites or stores, each under its own host name. Magento learns which one to show from two values the web server passes
with the request, `MAGE_RUN_CODE` and `MAGE_RUN_TYPE`. In madock you set both, one host name at a time.

(These are Magento's stores. madock's own [scopes](scopes.md), two environments for one project, are something else.)

## Several websites

This is the default way: a host name leads to a **website**. The website's code is a part of the setting's name:

```bash
madock config:set --name=nginx/hosts/base/name --value=shop.test
madock config:set --name=nginx/hosts/b2b/name --value=b2b.test
madock rebuild
```

`base` is the code of the website Magento creates itself. The other codes are in the table `store_website`:

```bash
madock db:execute "SELECT code, name FROM store_website"
```

Add every name to `/etc/hosts`, as for [the first project](first_project.md#3-point-the-name-at-your-machine).

## Several stores of one website

If the host names belong to stores inside the same website, website codes cannot tell them apart. Switch to **store** codes:

```bash
madock config:set --name=nginx/run_type --value=store
madock config:unset --name=nginx/hosts/base/name          # setup wrote it, and it is a website's code
madock config:set --name=nginx/hosts/store_code_1/name --value=example.com
madock config:set --name=nginx/hosts/store_code_2/name --value=example2.com
madock rebuild
```

`config:set` writes names in lower case. A code with capital letters has to go into the XML file, as shown below.

The codes are now those from the table `store`:

```bash
madock db:execute "SELECT code, name FROM store"
```

`nginx/run_type` is one for the whole project: all its host names mean websites, or all of them mean stores.

## The same as XML

For the project's own `.madock/config.xml`, so that the whole team has it:

```xml
<config>
    <scopes>
        <default>
            <nginx>
                <run_type>store</run_type>
                <hosts>
                    <store_code_1>
                        <name>example.com</name>
                    </store_code_1>
                    <store_code_2>
                        <name>example2.com</name>
                    </store_code_2>
                </hosts>
            </nginx>
        </default>
    </scopes>
</config>
```

---

**Back:** [Magento 2](magento.md) · **Next:** [MFTF](mftf.md)

**Related:** [Project configuration](config.md) · [Bring an existing project](deployment-guide.md) · [All pages](README.md)
