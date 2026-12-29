import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Rectangle {
    id: panel

    property int highlightId: -1
    property int tab: 0

    function focusAsk() { askField.forceActiveFocus() }
    function reveal(questionId) {
        const row = backend.assistant.rowOf(questionId)
        if (row < 0)
            return
        tab = 0
        cards.positionViewAtIndex(row, ListView.Contain)
        highlightId = questionId
        unhighlight.restart()
    }
    signal cardPicked(int questionId)

    Timer { id: unhighlight; interval: 1600; onTriggered: panel.highlightId = -1 }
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
                objectName: "summaryTab"
                glyph: "list"
                tip: panel.tab === 1 ? qsTr("Answers") : qsTr("Summary so far")
                checked: panel.tab === 1
                onClicked: panel.tab = panel.tab === 1 ? 0 : 1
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

        Rectangle {
            objectName: "previousMeeting"
            Layout.fillWidth: true
            Layout.preferredHeight: 30
            visible: backend.previous !== ""
            color: Qt.rgba(ui.accent.r, ui.accent.g, ui.accent.b, ui.light ? 0.06 : 0.08)
            RowLayout {
                anchors.fill: parent
                anchors.leftMargin: 14
                anchors.rightMargin: 14
                spacing: 6
                Glyph { name: "history"; size: 13; color: ui.accent }
                Label {
                    Layout.fillWidth: true
                    text: qsTr("Remembering: %1").arg(backend.previous)
                    color: ui.muted
                    font.pixelSize: 12
                    elide: Text.ElideRight
                }
            }
        }

        Flickable {
            objectName: "summaryView"
            Layout.fillWidth: true
            Layout.fillHeight: true
            visible: panel.tab === 1
            clip: true
            contentHeight: summaryColumn.implicitHeight + 28
            boundsBehavior: Flickable.StopAtBounds
            ScrollBar.vertical: ScrollBar {}
            ColumnLayout {
                id: summaryColumn
                x: 16
                y: 14
                width: parent.width - 32
                spacing: 10
                Label { text: qsTr("Summary so far"); color: ui.text; font.pixelSize: 14; font.weight: Font.DemiBold }
                Label {
                    objectName: "summaryText"
                    Layout.fillWidth: true
                    visible: backend.summary !== ""
                    text: backend.html(backend.summary)
                    textFormat: Text.StyledText
                    wrapMode: Text.Wrap
                    color: ui.text
                    font.pixelSize: 14
                    lineHeight: 1.3
                }
                Label {
                    Layout.fillWidth: true
                    visible: backend.summary === ""
                    wrapMode: Text.Wrap
                    text: qsTr("Once the meeting gets long, the assistant keeps a summary of the beginning here, so it never forgets what was agreed. Need one now? Use the buttons below.")
                    color: ui.muted
                    font.pixelSize: 13
                }
            }
        }

        Item {
            Layout.fillWidth: true
            Layout.fillHeight: true
            visible: panel.tab === 0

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
                delegate: AssistantCard {
                    highlighted: questionId > 0 && questionId === panel.highlightId
                    onHighlightedChanged: if (highlighted) expanded = true
                    onLocate: (id) => panel.cardPicked(id)
                }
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
        Flow {
            objectName: "quickAsks"
            Layout.fillWidth: true
            Layout.leftMargin: 12
            Layout.rightMargin: 12
            Layout.topMargin: 10
            spacing: 6
            Repeater {
                model: [
                    { glyph: "list", text: qsTr("Summary so far") },
                    { glyph: "sparkles", text: qsTr("What did we agree on?") },
                    { glyph: "question", text: qsTr("What is still open?") },
                    { glyph: "users", text: qsTr("Was my name mentioned?") }
                ]
                delegate: Chip {
                    required property var modelData
                    glyph: modelData.glyph
                    text: modelData.text
                    onClicked: {
                        panel.tab = 0
                        backend.ask(modelData.text)
                    }
                }
            }
        }
        RowLayout {
            Layout.fillWidth: true
            Layout.margins: 12
            Layout.topMargin: 8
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
