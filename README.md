# dev-ui: A button with your developer tools for Go

**[Example](https://sornisith.github.io/example/dev-ui)**

A button with a bug icon at the bottom right of every page while you develop. It lists the developer pages your app has: layout editor, settings, UI studio, monitor. Visitors never see it. Try it in the [live demo](https://sornisith.github.io/layout-demo/).

![Dev button](screenshot.png)

## Configuration

```go
err := devui.New(devui.Config{Router: r, Dev: true}).Init() // before the other modules
```

With `app-kit` it is already there.

### Config

| Field | Type | Default |
| --- | --- | --- |
| `Router` | `*gin.Engine` | required with `Dev` |
| `Dev` | `bool` | `false`; `true` = the button, never with `GIN_MODE=release` |
| `Prefix` | `string` | `/dev-tools.js`, address of the script |
| `Tools` | `[]Tool` | none; your own pages, at the end of the list |
| `Allow` | `func(*gin.Context) bool` | only this computer |

### Tools in the list

| Module | Name | Page |
| --- | --- | --- |
| [layout-module-app](https://github.com/SORNISITH/layout-module-app) | Layout dev | `/layout-dev` |
| [settings-api](https://github.com/SORNISITH/settings-api) | Settings dev | `/settings-dev` |
| [ui-studio](https://github.com/SORNISITH/ui-studio) | UI studio | `/studio` |
| [monitor-api](https://github.com/SORNISITH/monitor-api) | Monitor | `/admin/monitor` |

- A module that your app does not use is not in the list.
- Your own `Prefix` of a module works too, the address comes from the router.

## Custom

```go
devui.Config{Router: r, Dev: true, Tools: []devui.Tool{{Name: "Emails", URL: "/dev/emails"}}}
```

Colors of the list come from [theme-ui](https://github.com/SORNISITH/theme-ui).

## API

```go
func New(config Config) *Module
func (m *Module) Init() error
func (m *Module) Tools() []Tool // {Name: "Layout dev", URL: "/layout-dev"}
```

## Endpoints

| Method | Path | Returns |
| --- | --- | --- |
| GET | `/dev-tools.js` | the button, only for a browser on this computer |

## Limits

- No button on pages that the app packs with gzip, and on pages that allow no scripts.
