# Azure Subscription

## Segment Type

`az`

## What

Display the currently active [Azure][azure] subscription information, read from the Azure CLI profile
(`azureProfile.json` in `$AZURE_CONFIG_DIR`, `~/.azure` or `~/.Azure`).

## Sample Configuration

```yaml
prompt:
  - segments: ["az"]

az:
  type: "az"
  trailing_separator: ""
  foreground: "#000000"
  background: "#9ec3f0"
  template: "  {{ .EnvironmentName }}"
```

## Template

### Default Template

```template
{{ .Name }}
```

### Properties

- `.EnvironmentName`
  - Type: `string`
  - Description: Azure environment name
- `.HomeTenantID`
  - Type: `string`
  - Description: home tenant id
- `.ID`
  - Type: `string`
  - Description: subscription id
- `.IsDefault`
  - Type: `boolean`
  - Description: is the default subscription or not
- `.Name`
  - Type: `string`
  - Description: subscription name
- `.State`
  - Type: `string`
  - Description: subscription state
- `.TenantID`
  - Type: `string`
  - Description: tenant id
- `.TenantDisplayName`
  - Type: `string`
  - Description: tenant name
- `.User.Name`
  - Type: `string`
  - Description: user name
- `.User.Type`
  - Type: `string`
  - Description: user type
- `.Origin`
  - Type: `string`
  - Description: where we received the information from, always `CLI`

[azure]: https://azure.microsoft.com
