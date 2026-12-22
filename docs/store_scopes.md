# Store scopes (MAGE_RUN_TYPE): website vs store

If you use multiple stores within the same website and want to route by store code rather than website code, switch the run type from website to store.

- Default behavior: Madock uses website as the run type. You can see it in the main config:
  - File: madock/config.xml
  - Setting: <nginx><run_type>website</run_type></nginx>

- Project-level override: In your project configuration, set run_type to store to use store codes. Add or override the option in your project's config.xml:

Example (project config.xml):

```xml
<config>
    <scopes>
        <default>
            <nginx>
                <run_type>store</run_type>
            </nginx>
        </default>
    </scopes>
</config>
```

- Hosts mapping rules:
  - With run_type = website: map domains to website codes (the code from the store_website table in Magento).
  - With run_type = store: map domains to store codes (the code from the store table in Magento).

- Example question context and solution:
  You have multiple stores under the same website_code and adding another store (different store_code) didn't work. This is because the default run type routes by website. Set run_type to store in your project's config to route by store codes instead.

- Example hosts configuration with store codes (run_type = store):

```xml
<config>
    <scopes>
        <default>
            <nginx>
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

The same from the command line, one command per host. The code — a website code in website mode, a store code in store mode — is part of the setting's name:

```bash
madock config:set --name=nginx/run_type --value=store
madock config:set --name=nginx/hosts/store_code_1/name --value=example.com
madock config:set --name=nginx/hosts/store_code_2/name --value=example2.com
```

After changing run_type or the hosts, run:

```bash
madock rebuild
```
