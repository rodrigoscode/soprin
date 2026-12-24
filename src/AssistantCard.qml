import QtQuick
import QtQuick.Controls
import QtQuick.Controls.Material
import QtQuick.Layouts

Item {
    id: root

    required property int index
    required property int questionId
    required property string question
    required property string answer
    required property string html
    required property string agent
    required property string phase
    required property string error
    required property real latency
    required property bool mine

    width: ListView.view ? ListView.view.width : 380
    implicitHeight: card.height + 10

    opacity: 0
    Component.onCompleted: appear.start()
    NumberAnimation { id: appear; target: root; property: "opacity"; to: 1; duration: 220 }

    Rectangle {
        id: card
        x: 12
        y: 5
        width: parent.width - 24
        height: body.implicitHeight + 28
        radius: Math.min(ui.radius * 1.5, 14)
        color: ui.surface
        border.width: root.phase === "thinking" ? 1.5 : 1
        border.color: root.phase === "thinking" ? ui.accent : root.phase === "failed" ? Qt.rgba(ui.danger.r, ui.danger.g, ui.danger.b, 0.5) : ui.border
        Behavior on border.color { ColorAnimation { duration: 160 } }

        ColumnLayout {
            id: body
            anchors.left: parent.left
            anchors.right: parent.right
            anchors.top: parent.top
            anchors.margins: 14
            spacing: 10

            RowLayout {
                Layout.fillWidth: true
                spacing: 8
                Glyph {
                    Layout.alignment: Qt.AlignTop
                    Layout.topMargin: 2
                    name: root.mine ? "sparkles" : "question"
                    size: 14
                    stroke: 2.2
                    color: root.mine ? ui.accent : ui.warn
                }
                Label {
                    Layout.fillWidth: true
                    text: root.question
                    textFormat: Text.PlainText
                    wrapMode: Text.Wrap
                    maximumLineCount: 4
                    elide: Text.ElideRight
                    color: ui.text
                    font.pixelSize: 13
                    font.weight: Font.DemiBold
                }
            }

            Button {
                objectName: "suggest-" + root.questionId
                visible: root.phase === "detected"
                text: qsTr("Suggest an answer")
                flat: true
                focusPolicy: Qt.NoFocus
                Material.roundedScale: ui.radius
                Material.foreground: ui.accent
                onClicked: backend.answer(root.questionId)
            }

            RowLayout {
                visible: root.phase === "thinking"
                spacing: 5
                Repeater {
                    model: 3
                    delegate: Rectangle {
                        id: dot
                        required property int index
                        Layout.preferredWidth: 7
                        Layout.preferredHeight: 7
                        radius: 3.5
                        color: ui.accent
                        opacity: 0.3
                        SequentialAnimation on opacity {
                            running: root.phase === "thinking" && win.active
                            loops: Animation.Infinite
                            PauseAnimation { duration: dot.index * 160 }
                            NumberAnimation { to: 1; duration: 320 }
                            NumberAnimation { to: 0.3; duration: 320 }
                            PauseAnimation { duration: (2 - dot.index) * 160 }
                        }
                    }
                }
                Label { Layout.leftMargin: 4; text: qsTr("Thinking…"); color: ui.muted; font.pixelSize: 13 }
            }

            Label {
                objectName: "answerText"
                Layout.fillWidth: true
                visible: root.phase === "answered"
                text: root.html
                textFormat: Text.StyledText
                wrapMode: Text.Wrap
                color: ui.text
                font.pixelSize: 14
                lineHeight: 1.25
            }

            RowLayout {
                Layout.fillWidth: true
                visible: root.phase === "answered"
                spacing: 6
                Label {
                    Layout.fillWidth: true
                    text: qsTr("%1 · %2 s").arg(backend.agentLabel(root.agent)).arg((root.latency / 1000).toLocaleString(Qt.locale(), 'f', 1))
                    color: ui.faint
                    font.pixelSize: 11
                    elide: Text.ElideRight
                }
                IconButton { glyph: "copy"; size: 26; tip: qsTr("Copy the answer"); onClicked: backend.copyText(root.answer) }
            }

            Label {
                Layout.fillWidth: true
                visible: root.phase === "failed"
                text: root.error
                textFormat: Text.PlainText
                wrapMode: Text.Wrap
                maximumLineCount: 5
                elide: Text.ElideRight
                color: ui.danger
                font.pixelSize: 12
            }
            Button {
                visible: root.phase === "failed" && !root.mine
                text: qsTr("Try again")
                flat: true
                focusPolicy: Qt.NoFocus
                Material.roundedScale: ui.radius
                onClicked: backend.answer(root.questionId)
            }
        }
    }
}
