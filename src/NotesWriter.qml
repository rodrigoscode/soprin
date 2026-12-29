import QtQuick
import QtQuick.Controls
import QtQuick.Controls.Material
import QtQuick.Layouts

RowLayout {
    id: root

    property bool again: false
    readonly property bool writing: backend.notesState === "writing" && backend.notesDir === backend.historyDir

    spacing: 8

    ComboBox {
        id: template
        objectName: "notesTemplateBox"
        Layout.preferredWidth: 180
        enabled: !root.writing
        model: backend.templates
        textRole: "label"
        valueRole: "name"
        Material.roundedScale: ui.radius
        Component.onCompleted: currentIndex = Math.max(0, indexOfValue(backend.notesTemplate))
    }
    Button {
        objectName: "writeNotes"
        enabled: !root.writing && backend.agent !== "nenhum"
        text: root.writing ? qsTr("Writing…") : root.again ? qsTr("Rewrite the notes") : qsTr("Write the notes")
        highlighted: !root.again
        Material.roundedScale: ui.radius
        onClicked: backend.writeNotes(backend.historyDir, template.currentValue || "")
    }
    BusyIndicator { visible: root.writing; running: visible; Layout.preferredWidth: 24; Layout.preferredHeight: 24 }
}
