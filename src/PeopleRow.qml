import QtQuick
import QtQuick.Controls
import "fmt.js" as Fmt

Flow {
    id: root

    property var people: []
    property real total: 0
    signal renameRequested(string person, string name, int number)

    spacing: 6
    visible: people.length > 0

    Label {
        height: 26
        verticalAlignment: Text.AlignVCenter
        text: qsTr("Who spoke")
        color: ui.faint
        font.pixelSize: 12
    }
    Repeater {
        model: root.people
        delegate: Rectangle {
            id: chip
            required property var modelData
            readonly property color tone: Fmt.personTone(ui.others, modelData.index)
            readonly property string label: modelData.name !== "" ? modelData.name : qsTr("Person %1").arg(modelData.number)
            objectName: "person_" + modelData.id
            height: 26
            width: row.implicitWidth + 18
            radius: 13
            color: hover.hovered ? Qt.rgba(tone.r, tone.g, tone.b, 0.22) : Qt.rgba(tone.r, tone.g, tone.b, 0.12)
            border.color: Qt.rgba(tone.r, tone.g, tone.b, 0.4)
            Row {
                id: row
                anchors.centerIn: parent
                spacing: 6
                Rectangle { width: 8; height: 8; radius: 4; color: chip.tone; anchors.verticalCenter: parent.verticalCenter }
                Label { text: chip.label; color: ui.text; font.pixelSize: 12; font.weight: Font.DemiBold; anchors.verticalCenter: parent.verticalCenter }
                Label {
                    visible: root.total > 0
                    text: Math.round(100 * chip.modelData.seconds / root.total) + "%"
                    color: ui.muted
                    font.pixelSize: 12
                    anchors.verticalCenter: parent.verticalCenter
                }
                Glyph { name: "edit"; size: 11; stroke: 2; color: ui.faint; anchors.verticalCenter: parent.verticalCenter; visible: hover.hovered }
            }
            HoverHandler { id: hover; cursorShape: Qt.PointingHandCursor }
            TapHandler { onTapped: root.renameRequested(chip.modelData.id, chip.modelData.name, chip.modelData.number) }
            ToolTip.visible: hover.hovered
            ToolTip.delay: 400
            ToolTip.text: qsTr("Give this voice a name")
        }
    }
}
