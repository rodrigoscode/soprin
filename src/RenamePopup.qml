import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Popup {
    id: root

    property string person
    property int number
    signal renamed(string person, string name)

    function ask(person, name, number) {
        root.person = person
        root.number = number
        field.text = name
        open()
        field.forceActiveFocus()
        field.selectAll()
    }

    parent: Overlay.overlay
    anchors.centerIn: parent
    width: 360
    modal: true
    padding: 20
    background: Rectangle { radius: ui.radius * 1.5; color: ui.surface; border.color: ui.border }

    function save() {
        root.renamed(root.person, field.text.trim())
        close()
    }

    ColumnLayout {
        anchors.fill: parent
        spacing: 12
        Label {
            text: qsTr("Who is Person %1?").arg(root.number)
            color: ui.text
            font.pixelSize: 16
            font.weight: Font.DemiBold
        }
        TextField {
            id: field
            objectName: "renameField"
            Layout.fillWidth: true
            placeholderText: qsTr("Name")
            onAccepted: root.save()
        }
        Label {
            Layout.fillWidth: true
            text: qsTr("Soprin remembers this voice on this computer and names it in the next meetings.")
            wrapMode: Text.Wrap
            color: ui.muted
            font.pixelSize: 12
        }
        RowLayout {
            Layout.fillWidth: true
            Button {
                flat: true
                visible: field.text !== ""
                text: qsTr("Back to Person %1").arg(root.number)
                onClicked: { field.text = ""; root.save() }
            }
            Item { Layout.fillWidth: true }
            Button { flat: true; text: qsTr("Cancel"); onClicked: root.close() }
            Button { objectName: "renameSave"; text: qsTr("Save"); highlighted: true; onClicked: root.save() }
        }
    }
}
