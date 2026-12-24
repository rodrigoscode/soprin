import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

AbstractButton {
    id: root

    readonly property bool interview: backend.mode === "entrevista"

    objectName: "modeChip"
    focusPolicy: Qt.NoFocus
    hoverEnabled: true
    implicitHeight: 34
    implicitWidth: row.implicitWidth + 26
    onClicked: backend.mode = interview ? "reuniao" : "entrevista"

    ToolTip.visible: hovered
    ToolTip.delay: 400
    ToolTip.text: interview ? qsTr("Suggests what you, the candidate, can say") : qsTr("Suggests replies and points to consider")

    background: Rectangle {
        radius: 17
        color: root.hovered ? ui.raised : "transparent"
        border.color: ui.border
    }
    contentItem: Item {
        RowLayout {
            id: row
            anchors.centerIn: parent
            spacing: 7
            Glyph { name: root.interview ? "briefcase" : "users"; size: 15; color: ui.muted }
            Label { text: root.interview ? qsTr("Interview") : qsTr("Meeting"); font.pixelSize: 13; color: ui.text }
        }
    }
}
