import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Rectangle {
    id: panel

    function focusAsk() { askField.forceActiveFocus() }
    function send() {
        if (askField.text.trim() === "")
            return
        backend.ask(askField.text)
        askField.text = ""
    }

    radius: Math.min(ui.radius * 1.5, 16)
    color: ui.sidebar
    border.color: ui.border
    clip: true

    ColumnLayout {
        anchors.fill: parent
        spacing: 0

        RowLayout {
            Layout.fillWidth: true
            Layout.margins: 14
            Layout.bottomMargin: 12
            spacing: 10
            Rectangle {
                Layout.preferredWidth: 32
                Layout.preferredHeight: 32
                radius: 16
                gradient: Gradient {
                    GradientStop { position: 0; color: ui.accent }
                    GradientStop { position: 1; color: ui.others }
                }
                Glyph { anchors.centerIn: parent; name: "sparkles"; size: 16; color: ui.light ? "white" : ui.bg }
            }
            ColumnLayout {
                Layout.fillWidth: true
                spacing: 0
                Label { text: qsTr("Assistant"); color: ui.text; font.pixelSize: 15; font.weight: Font.DemiBold }
                Label {
                    objectName: "assistantSubtitle"
                    Layout.fillWidth: true
                    text: (backend.meetingMode === "entrevista" ? qsTr("Interview") : qsTr("Meeting")) + " · " + backend.agentLabel(backend.meetingAgent)
                    color: ui.muted
                    font.pixelSize: 12
                    elide: Text.ElideRight
                }
            }
            IconButton {
                objectName: "answerLatest"
                glyph: "sparkles"
                tip: qsTr("Answer the latest question (A)")
                enabled: backend.questions > 0
                opacity: enabled ? 1 : 0.4
                onClicked: backend.answer(0)
            }
            IconButton {
                glyph: "copy"
                tip: qsTr("Copy the answers")
                enabled: backend.assistant.count > 0
                opacity: enabled ? 1 : 0.4
                onClicked: backend.copyText(backend.assistant.plainText())
            }
        }
        Rectangle { Layout.fillWidth: true; Layout.preferredHeight: 1; color: ui.border }

        Item {
            Layout.fillWidth: true
            Layout.fillHeight: true

            ListView {
                id: cards
                objectName: "assistantCards"
                anchors.fill: parent
                clip: true
                topMargin: 6
                bottomMargin: 6
                model: backend.assistant
                boundsBehavior: Flickable.StopAtBounds
                ScrollBar.vertical: ScrollBar {}
                onCountChanged: Qt.callLater(positionViewAtBeginning)
                delegate: AssistantCard {}
            }

            ColumnLayout {
                anchors.centerIn: parent
                width: parent.width - 56
                visible: cards.count === 0
                spacing: 10
                Glyph { Layout.alignment: Qt.AlignHCenter; name: "sparkles"; size: 30; stroke: 1.5; color: ui.faint }
                Label {
                    Layout.fillWidth: true
                    horizontalAlignment: Text.AlignHCenter
                    wrapMode: Text.Wrap
                    text: qsTr("Questions from the call show up here, with a suggested answer.")
                    color: ui.muted
                    font.pixelSize: 13
                }
                Label {
                    Layout.fillWidth: true
                    horizontalAlignment: Text.AlignHCenter
                    wrapMode: Text.Wrap
                    text: qsTr("Press A to answer the latest one, or ask anything below.")
                    color: ui.faint
                    font.pixelSize: 12
                }
            }
        }

        Rectangle { Layout.fillWidth: true; Layout.preferredHeight: 1; color: ui.border }
        RowLayout {
            Layout.fillWidth: true
            Layout.margins: 12
            spacing: 8
            Rectangle {
                Layout.fillWidth: true
                Layout.preferredHeight: 40
                radius: Math.min(ui.radius, 20)
                color: ui.surface
                border.color: askField.activeFocus ? ui.accent : ui.border
                Behavior on border.color { ColorAnimation { duration: 120 } }
                TextInput {
                    id: askField
                    objectName: "askField"
                    anchors.fill: parent
                    anchors.leftMargin: 14
                    anchors.rightMargin: 10
                    verticalAlignment: TextInput.AlignVCenter
                    color: ui.text
                    selectionColor: ui.accent
                    selectedTextColor: ui.onAccent
                    font.pixelSize: 13
                    clip: true
                    Keys.onReturnPressed: panel.send()
                    Keys.onEnterPressed: panel.send()
                    Keys.onEscapePressed: focus = false
                    Label {
                        anchors.fill: parent
                        verticalAlignment: Text.AlignVCenter
                        visible: askField.text === ""
                        text: qsTr("Ask about the meeting…  Ctrl+K")
                        color: ui.faint
                        font.pixelSize: 13
                        elide: Text.ElideRight
                    }
                }
            }
            IconButton {
                objectName: "askSend"
                glyph: "send"
                tip: qsTr("Ask")
                tone: ui.accent
                enabled: askField.text.trim() !== ""
                opacity: enabled ? 1 : 0.4
                onClicked: panel.send()
            }
        }
    }
}
