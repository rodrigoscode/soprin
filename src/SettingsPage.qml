import QtQuick
import QtQuick.Controls
import QtQuick.Controls.Material
import QtQuick.Layouts

Flickable {
    id: page

    contentHeight: column.implicitHeight + 48
    clip: true
    boundsBehavior: Flickable.StopAtBounds
    ScrollBar.vertical: ScrollBar {}

    component Section: Label {
        Layout.topMargin: 18
        font.pixelSize: 12
        font.weight: Font.Bold
        font.letterSpacing: 1.2
        color: ui.faint
    }
    component Card: Rectangle {
        default property alias content: inner.data
        Layout.fillWidth: true
        implicitHeight: inner.implicitHeight + 36
        radius: Math.min(ui.radius * 1.5, 14)
        color: ui.surface
        border.color: ui.border
        ColumnLayout {
            id: inner
            anchors.fill: parent
            anchors.margins: 18
            spacing: 14
        }
    }

    ColumnLayout {
        id: column
        x: Math.max(24, (page.width - width) / 2)
        y: 24
        width: Math.min(page.width - 48, 720)
        spacing: 10

        Label { text: qsTr("Settings"); font.family: ui.display; font.pixelSize: 30; font.weight: Font.Medium; color: ui.text }

        Section { text: qsTr("APPEARANCE") }
        RowLayout {
            Layout.fillWidth: true
            spacing: 12
            Repeater {
                model: [
                    { mode: "system", name: qsTr("Omarchy theme"), glyph: "monitor" },
                    { mode: "light", name: qsTr("Light"), glyph: "sun" },
                    { mode: "dark", name: qsTr("Dark"), glyph: "moon" }
                ]
                delegate: AbstractButton {
                    id: option
                    required property var modelData
                    readonly property var swatch: ui.preview(modelData.mode, ui.bg)
                    readonly property bool selected: ui.mode === modelData.mode
                    objectName: "appearance-" + modelData.mode
                    Layout.fillWidth: true
                    implicitHeight: 164
                    hoverEnabled: true
                    focusPolicy: Qt.NoFocus
                    onClicked: ui.mode = modelData.mode
                    background: Rectangle {
                        radius: Math.min(ui.radius * 1.5, 14)
                        color: ui.surface
                        border.width: option.selected ? 2 : 1
                        border.color: option.selected ? ui.accent : option.hovered ? ui.faint : ui.border
                    }
                    contentItem: ColumnLayout {
                        spacing: 10
                        Rectangle {
                            Layout.fillWidth: true
                            Layout.preferredHeight: 86
                            Layout.margins: 10
                            Layout.bottomMargin: 0
                            radius: Math.min(ui.radius, 8)
                            color: option.swatch.bg
                            border.color: option.swatch.border
                            clip: true
                            Rectangle { width: 34; height: parent.height; color: option.swatch.sidebar }
                            Column {
                                x: 44
                                y: 12
                                spacing: 7
                                Rectangle { width: 70; height: 14; radius: 7; color: option.swatch.others; opacity: 0.35 }
                                Rectangle { width: 96; height: 14; radius: 7; color: option.swatch.surface; border.color: option.swatch.border }
                                Rectangle { x: 26; width: 60; height: 14; radius: 7; color: option.swatch.accent; opacity: 0.55 }
                            }
                            Rectangle {
                                anchors.right: parent.right
                                anchors.bottom: parent.bottom
                                anchors.margins: 10
                                width: 22
                                height: 22
                                radius: 11
                                color: option.swatch.accent
                            }
                        }
                        RowLayout {
                            Layout.leftMargin: 12
                            Layout.rightMargin: 12
                            Layout.bottomMargin: 12
                            spacing: 8
                            Glyph { name: option.modelData.glyph; size: 16; color: option.selected ? ui.accent : ui.muted }
                            Label { text: option.modelData.name; color: ui.text; font.pixelSize: 13; Layout.fillWidth: true; elide: Text.ElideRight }
                            Rectangle {
                                Layout.preferredWidth: 16
                                Layout.preferredHeight: 16
                                radius: 8
                                color: "transparent"
                                border.color: option.selected ? ui.accent : ui.faint
                                border.width: 2
                                Rectangle { anchors.centerIn: parent; width: 8; height: 8; radius: 4; color: ui.accent; visible: option.selected }
                            }
                        }
                    }
                }
            }
        }

        Section { text: qsTr("TRANSCRIPTION") }
        Card {
            RowLayout {
                Layout.fillWidth: true
                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 2
                    Label { text: qsTr("Pause that ends a sentence"); color: ui.text; font.pixelSize: 14 }
                    Label {
                        Layout.fillWidth: true
                        wrapMode: Text.Wrap
                        text: qsTr("Shorter shows text sooner, but cuts more sentences in half.")
                        color: ui.muted
                        font.pixelSize: 12
                    }
                }
                Label {
                    text: qsTr("%1 ms").arg(pause.value.toLocaleString(Qt.locale(), 'f', 0))
                    color: ui.accent
                    font.family: "monospace"
                }
            }
            Slider {
                id: pause
                objectName: "pauseSlider"
                Layout.fillWidth: true
                from: 200
                to: 1500
                stepSize: 50
                value: backend.pauseMs
                enabled: !backend.recording
                onMoved: backend.pauseMs = value
            }
            Rectangle { Layout.fillWidth: true; Layout.preferredHeight: 1; color: ui.border }
            RowLayout {
                Layout.fillWidth: true
                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 2
                    Label { text: qsTr("Longest stretch of speech"); color: ui.text; font.pixelSize: 14 }
                    Label {
                        Layout.fillWidth: true
                        wrapMode: Text.Wrap
                        text: qsTr("Someone talking without a pause is cut here, so their words still show up while they talk.")
                        color: ui.muted
                        font.pixelSize: 12
                    }
                }
                Label {
                    text: qsTr("%1 s").arg((chunk.value / 1000).toLocaleString(Qt.locale(), 'f', 0))
                    color: ui.accent
                    font.family: "monospace"
                }
            }
            Slider {
                id: chunk
                Layout.fillWidth: true
                from: 3000
                to: 20000
                stepSize: 1000
                value: backend.maxChunkMs
                enabled: !backend.recording
                onMoved: backend.maxChunkMs = value
            }
            Rectangle { Layout.fillWidth: true; Layout.preferredHeight: 1; color: ui.border }
            RowLayout {
                Layout.fillWidth: true
                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 2
                    Label { text: qsTr("Record the computer's audio"); color: ui.text; font.pixelSize: 14 }
                    Label {
                        Layout.fillWidth: true
                        wrapMode: Text.Wrap
                        text: qsTr("What the others say in the call. Turn it off to transcribe only your microphone.")
                        color: ui.muted
                        font.pixelSize: 12
                    }
                }
                Switch {
                    checked: backend.systemAudio
                    enabled: !backend.recording
                    onToggled: backend.systemAudio = checked
                }
            }
            Label {
                visible: backend.recording
                text: qsTr("These apply from the next recording.")
                color: ui.warn
                font.pixelSize: 12
            }
        }

        Section { text: qsTr("ASSISTANT") }
        Card {
            RowLayout {
                Layout.fillWidth: true
                spacing: 10
                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 2
                    Label { text: qsTr("AI agents"); color: ui.text; font.pixelSize: 14 }
                    Label {
                        Layout.fillWidth: true
                        wrapMode: Text.Wrap
                        text: qsTr("soprin uses the command-line tool of each agent with your own account. Pick the one that answers in the next recordings.")
                        color: ui.muted
                        font.pixelSize: 12
                    }
                }
                IconButton {
                    objectName: "refreshAgents"
                    glyph: "refresh"
                    tip: qsTr("Check again")
                    onClicked: backend.refreshAgents()
                    RotationAnimation on rotation {
                        running: backend.agentsLoading
                        from: 0
                        to: 360
                        duration: 900
                        loops: Animation.Infinite
                        onStopped: parent.rotation = 0
                    }
                }
            }
            Repeater {
                model: backend.agents
                delegate: ColumnLayout {
                    id: agentItem
                    required property var modelData
                    required property int index
                    Layout.fillWidth: true
                    spacing: 14
                    Rectangle { Layout.fillWidth: true; Layout.preferredHeight: 1; color: ui.border }
                    AgentRow { modelData: agentItem.modelData }
                }
            }
            Rectangle { Layout.fillWidth: true; Layout.preferredHeight: 1; color: ui.border }
            RowLayout {
                Layout.fillWidth: true
                RadioButton {
                    objectName: "agentUse-nenhum"
                    text: qsTr("No assistant: only transcribe")
                    checked: backend.agent === "nenhum"
                    focusPolicy: Qt.NoFocus
                    onClicked: backend.agent = "nenhum"
                }
            }
        }
        Card {
            RowLayout {
                Layout.fillWidth: true
                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 2
                    Label { text: qsTr("Answer questions by itself"); color: ui.text; font.pixelSize: 14 }
                    Label {
                        Layout.fillWidth: true
                        wrapMode: Text.Wrap
                        text: qsTr("When someone in the call asks something, a suggestion shows up at once. Off: only when you press A.")
                        color: ui.muted
                        font.pixelSize: 12
                    }
                }
                Switch {
                    objectName: "autoAnswer"
                    checked: backend.autoAnswer
                    onToggled: backend.autoAnswer = checked
                }
            }
            Rectangle { Layout.fillWidth: true; Layout.preferredHeight: 1; color: ui.border }
            RowLayout {
                Layout.fillWidth: true
                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 2
                    Label { text: qsTr("Kind of conversation"); color: ui.text; font.pixelSize: 14 }
                    Label {
                        Layout.fillWidth: true
                        wrapMode: Text.Wrap
                        text: qsTr("In an interview it speaks as you, the candidate, using only what your files say.")
                        color: ui.muted
                        font.pixelSize: 12
                    }
                }
                ComboBox {
                    objectName: "modeBox"
                    Layout.preferredWidth: 180
                    textRole: "text"
                    valueRole: "key"
                    model: [{ key: "reuniao", text: qsTr("Meeting") }, { key: "entrevista", text: qsTr("Interview") }]
                    currentIndex: backend.mode === "entrevista" ? 1 : 0
                    onActivated: backend.mode = currentValue
                    Material.roundedScale: ui.radius
                }
            }
            Rectangle { Layout.fillWidth: true; Layout.preferredHeight: 1; color: ui.border }
            ColumnLayout {
                Layout.fillWidth: true
                spacing: 6
                Label { text: qsTr("About you"); color: ui.text; font.pixelSize: 14 }
                Label {
                    Layout.fillWidth: true
                    wrapMode: Text.Wrap
                    text: qsTr("Files with your context, such as a résumé or the job post, one path per line. The assistant reads them at the start of each recording.")
                    color: ui.muted
                    font.pixelSize: 12
                }
                TextArea {
                    objectName: "profileField"
                    Layout.fillWidth: true
                    Layout.preferredHeight: 92
                    text: backend.profile
                    placeholderText: "~/Documentos/curriculo.md"
                    wrapMode: TextEdit.NoWrap
                    font.family: "monospace"
                    font.pixelSize: 12
                    Material.roundedScale: ui.radius
                    Material.containerStyle: Material.Outlined
                    onEditingFinished: backend.profile = text
                }
            }
            Label {
                visible: backend.recording
                text: qsTr("These apply from the next recording.")
                color: ui.warn
                font.pixelSize: 12
            }
        }

        Section { text: qsTr("NOTES") }
        Card {
            RowLayout {
                Layout.fillWidth: true
                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 2
                    Label { text: qsTr("Write notes when recording stops"); color: ui.text; font.pixelSize: 14 }
                    Label {
                        Layout.fillWidth: true
                        wrapMode: Text.Wrap
                        text: qsTr("The assistant turns the transcript into notes with decisions, actions and open questions, saved next to the meeting.")
                        color: ui.muted
                        font.pixelSize: 12
                    }
                }
                Switch {
                    objectName: "autoNotes"
                    checked: backend.autoNotes
                    onToggled: backend.autoNotes = checked
                }
            }
            Rectangle { Layout.fillWidth: true; Layout.preferredHeight: 1; color: ui.border }
            RowLayout {
                Layout.fillWidth: true
                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 2
                    Label { text: qsTr("Template"); color: ui.text; font.pixelSize: 14 }
                    Label {
                        Layout.fillWidth: true
                        wrapMode: Text.Wrap
                        text: qsTr("Automatic follows the kind of conversation. Your own templates are .md files in ~/.config/soprin/modelos.")
                        color: ui.muted
                        font.pixelSize: 12
                    }
                }
                ComboBox {
                    objectName: "templateBox"
                    Layout.preferredWidth: 180
                    textRole: "label"
                    valueRole: "name"
                    model: [{ name: "", label: qsTr("Automatic") }].concat(backend.templates)
                    currentIndex: Math.max(0, indexOfValue(backend.notesTemplate))
                    onActivated: backend.notesTemplate = currentValue
                    Material.roundedScale: ui.radius
                }
            }
        }

        Section { text: qsTr("VOICES") }
        Card {
            objectName: "voicesCard"
            RowLayout {
                Layout.fillWidth: true
                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 2
                    Label { text: qsTr("Tell apart the people in the call"); color: ui.text; font.pixelSize: 14 }
                    Label {
                        Layout.fillWidth: true
                        wrapMode: Text.Wrap
                        text: qsTr("Others becomes Person 1, Person 2… by the sound of each voice. It runs on this computer and never delays the transcript.")
                        color: ui.muted
                        font.pixelSize: 12
                    }
                }
                Switch {
                    objectName: "separateVoices"
                    checked: backend.separateVoices
                    onToggled: backend.separateVoices = checked
                }
            }
            Rectangle { Layout.fillWidth: true; Layout.preferredHeight: 1; color: ui.border }
            RowLayout {
                Layout.fillWidth: true
                spacing: 10
                Rectangle {
                    Layout.preferredWidth: 8
                    Layout.preferredHeight: 8
                    radius: 4
                    color: backend.voices.ready ? ui.success : ui.warn
                }
                Label {
                    objectName: "voicesState"
                    Layout.fillWidth: true
                    wrapMode: Text.Wrap
                    text: backend.voicesBusy ? qsTr("Downloading the voice model…")
                        : backend.voices.ready ? qsTr("Ready")
                        : !backend.voices.model ? qsTr("The voice model is not on this computer yet (%1 MB).").arg(backend.voices.model_mb || 25)
                        : qsTr("Not working: %1").arg(backend.voices.error || "")
                    color: ui.text
                    font.pixelSize: 13
                }
                BusyIndicator { running: backend.voicesBusy; visible: running; Layout.preferredWidth: 22; Layout.preferredHeight: 22 }
                Button {
                    objectName: "downloadVoices"
                    visible: !backend.voices.model && !backend.voicesBusy
                    text: qsTr("Download")
                    highlighted: true
                    onClicked: backend.downloadVoices()
                }
            }
            Rectangle { Layout.fillWidth: true; Layout.preferredHeight: 1; color: ui.border; visible: knownRow.visible }
            RowLayout {
                id: knownRow
                Layout.fillWidth: true
                visible: (backend.voices.known || []).length > 0
                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 2
                    Label { text: qsTr("Remembered voices"); color: ui.text; font.pixelSize: 14 }
                    Label {
                        objectName: "knownVoices"
                        Layout.fillWidth: true
                        wrapMode: Text.Wrap
                        text: (backend.voices.known || []).join(", ")
                        color: ui.muted
                        font.pixelSize: 12
                    }
                }
                Button {
                    flat: true
                    text: qsTr("Forget all")
                    onClicked: backend.forgetVoices()
                }
            }
        }
    }
}
