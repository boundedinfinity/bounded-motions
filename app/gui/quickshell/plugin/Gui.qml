// Bounded Motions popup. Layout follows docs/gui.drawio:
//
//   +------+----------------------------------+
//   | ICON | NAME > PANE > TAB > ELEMENT      |  header
//   +------------------+----------------------+
//   | AVAILABLE STATES | CONTEXT HELP         |  body
//   +------------------+----------------------+
//   | TOAST            | Bounded Motions: VER |  footer
//   +------------------+----------------------+
//
// The window is a layer-shell surface anchored to the top edge. It keeps
// clear of the bar's reserved zone (exclusionMode Normal, exclusiveZone 0),
// so it sits directly below the bar without reserving space of its own.
import Quickshell
import Quickshell.Hyprland
import Quickshell.Wayland
import QtQuick
import QtQuick.Layouts
import qs.Commons
import qs.Commons as Commons
import qs.Ui

Item {
  id: root

  property string omarchyPath: Quickshell.env("OMARCHY_PATH")
  property var shell: null
  property var manifest: null

  property bool opened: false

  // Placeholder content until the Go engine feeds real state.
  property var breadcrumb: ["NAME", "PANE", "TAB", "ELEMENT"]
  property var availableStates: []
  property string contextHelp: ""
  property string toast: ""

  readonly property string pluginId: (root.manifest && root.manifest.id) || "bounded-motions.gui"
  readonly property string version: (root.manifest && root.manifest.version) || ""

  readonly property color background: Commons.Color.menu.background
  readonly property color foreground: Commons.Color.menu.text
  readonly property color accent: Commons.Color.accent
  readonly property color muted: Commons.Color.muted
  readonly property color sectionFill: Style.normalFill
  readonly property color divider: Util.alpha(Commons.Color.menu.text, 0.18)
  readonly property var borderSpec: Border.surfaceSpec("menu", "border", Commons.Color.menu.border, Math.max(1, Style.space(2)))
  readonly property string fontFamily: Style.font.menuFamily

  // Wireframe proportions: 410 x 370 with 60px header and footer.
  readonly property int cardWidth: Style.space(410)
  readonly property int headerHeight: Style.space(60)
  readonly property int bodyHeight: Style.space(250)
  readonly property int footerHeight: Style.space(60)
  readonly property int iconWidth: Style.space(50)

  function open(payloadJson) {
    var payload = ({})
    try { payload = JSON.parse(payloadJson || "{}") } catch (e) { payload = ({}) }
    if (Array.isArray(payload.breadcrumb)) root.breadcrumb = payload.breadcrumb
    if (Array.isArray(payload.availableStates)) root.availableStates = payload.availableStates
    if (typeof payload.contextHelp === "string") root.contextHelp = payload.contextHelp
    if (typeof payload.toast === "string") root.toast = payload.toast

    root.opened = true
    Qt.callLater(function() { keyCatcher.forceActiveFocus() })
  }

  function close() {
    root.opened = false
  }

  function dismiss() {
    root.opened = false
    if (root.shell && typeof root.shell.hide === "function")
      root.shell.hide(root.pluginId)
  }

  // Content hash of the plugin files, added to the installed manifest by the
  // Go binary. `bounded-motions gui open` polls it over
  // `omarchy-shell shell call` to know the shell has loaded the current code.
  function revision() {
    return (root.manifest && root.manifest.revision) || ""
  }

  function isOpen() {
    return root.opened ? "true" : "false"
  }

  function toggle() {
    if (root.opened) root.dismiss()
    else root.open("{}")
  }

  function focusedScreen() {
    var monitor = Hyprland.focusedMonitor
    var name = monitor ? String(monitor.name || "") : ""
    for (var i = 0; i < Quickshell.screens.length; i++) {
      if (Quickshell.screens[i].name === name) return Quickshell.screens[i]
    }
    return Quickshell.screens.length > 0 ? Quickshell.screens[0] : null
  }

  component Label: Text {
    textFormat: Text.PlainText
    color: root.foreground
    font.family: root.fontFamily
    font.pixelSize: Style.font.body
    elide: Text.ElideRight
    verticalAlignment: Text.AlignVCenter
  }

  component Section: Rectangle {
    color: root.sectionFill
    border.color: root.divider
    border.width: Style.spacing.hairline
  }

  PanelWindow {
    id: window

    property var targetScreen: null

    visible: root.opened && !!targetScreen
    screen: targetScreen
    color: "transparent"

    anchors.top: true
    margins.top: Style.gapsOut
    implicitWidth: card.width
    implicitHeight: card.height

    exclusionMode: ExclusionMode.Normal
    exclusiveZone: 0
    WlrLayershell.namespace: "bounded-motions"
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.Exclusive

    Connections {
      target: root
      function onOpenedChanged() {
        window.targetScreen = root.opened ? root.focusedScreen() : null
      }
    }

    BorderSurface {
      id: card
      width: root.cardWidth
      height: root.headerHeight + root.bodyHeight + root.footerHeight + borderTop + borderBottom
      radius: Style.cornerRadius
      color: root.background
      borderSpec: root.borderSpec
      clip: true

      Item {
        id: keyCatcher
        anchors.fill: parent
        focus: true

        Keys.onPressed: function(event) {
          if (event.key === Qt.Key_Escape) {
            root.dismiss()
            event.accepted = true
          }
        }
      }

      ColumnLayout {
        anchors.fill: parent
        anchors.topMargin: card.borderTop
        anchors.rightMargin: card.borderRight
        anchors.bottomMargin: card.borderBottom
        anchors.leftMargin: card.borderLeft
        spacing: 0

        // Header: icon + breadcrumb.
        Section {
          Layout.fillWidth: true
          Layout.preferredHeight: root.headerHeight

          RowLayout {
            anchors.fill: parent
            spacing: 0

            Section {
              Layout.preferredWidth: root.iconWidth
              Layout.fillHeight: true

              Label {
                anchors.centerIn: parent
                text: "BM"
                font.pixelSize: Style.font.iconLarge
                font.bold: true
              }
            }

            Row {
              Layout.fillWidth: true
              Layout.fillHeight: true
              Layout.leftMargin: Style.spacing.xl
              spacing: Style.spacing.md

              Repeater {
                model: root.breadcrumb

                Row {
                  required property var modelData
                  required property int index
                  readonly property bool last: index === root.breadcrumb.length - 1
                  height: parent.height
                  spacing: Style.spacing.md

                  Label {
                    height: parent.height
                    text: String(modelData)
                    font.pixelSize: Style.font.heading
                    font.bold: true
                    color: parent.last ? root.accent : root.muted
                  }

                  Label {
                    visible: !parent.last
                    height: parent.height
                    text: Commons.I18n.rightToLeft ? "<" : ">"
                    font.pixelSize: Style.font.display
                    font.bold: true
                    color: root.divider
                  }
                }
              }
            }
          }
        }

        // Body: available states + context help.
        RowLayout {
          Layout.fillWidth: true
          Layout.preferredHeight: root.bodyHeight
          spacing: 0

          Section {
            Layout.fillWidth: true
            Layout.fillHeight: true
            Layout.preferredWidth: 1

            Label {
              anchors.fill: parent
              anchors.margins: Style.spacing.xl
              verticalAlignment: Text.AlignTop
              wrapMode: Text.WordWrap
              elide: Text.ElideNone
              text: root.availableStates.length > 0 ? root.availableStates.join("\n") : "AVAILABLE STATES"
              opacity: root.availableStates.length > 0 ? 1 : 0.58
            }
          }

          Section {
            Layout.fillWidth: true
            Layout.fillHeight: true
            Layout.preferredWidth: 1

            Label {
              anchors.fill: parent
              anchors.margins: Style.spacing.xl
              verticalAlignment: Text.AlignTop
              wrapMode: Text.WordWrap
              elide: Text.ElideNone
              text: root.contextHelp || "CONTEXT HELP"
              opacity: root.contextHelp ? 1 : 0.58
            }
          }
        }

        // Footer: toast + version.
        Section {
          Layout.fillWidth: true
          Layout.preferredHeight: root.footerHeight

          RowLayout {
            anchors.fill: parent
            spacing: 0

            Section {
              Layout.fillWidth: true
              Layout.fillHeight: true

              Label {
                anchors.fill: parent
                anchors.leftMargin: Style.spacing.xl
                anchors.rightMargin: Style.spacing.xl
                text: root.toast || "TOAST"
                opacity: root.toast ? 1 : 0.58
              }
            }

            Section {
              Layout.preferredWidth: versionLabel.implicitWidth + Style.spacing.xl * 2
              Layout.fillHeight: true

              Label {
                id: versionLabel
                anchors.centerIn: parent
                font.pixelSize: Style.font.bodySmall
                text: "Bounded Motions: " + root.version
              }
            }
          }
        }
      }
    }
  }
}
