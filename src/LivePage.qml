import QtQuick
import QtQuick.Controls
import QtQuick.Controls.Material
import QtQuick.Layouts
import "fmt.js" as Fmt

Item {
    id: page

    property alias titleInput: titleField
    property alias contextInput: contextField
    property alias searchInput: search
    property alias assistantPanel: assistant
    readonly property real level: Math.max(backend.meLevel, backend.othersLevel)
    property string dismissedNotes: ""

    function locate(questionId) {
        const row = backend.liveRowOfQuestion(questionId)
        if (row < 0)
            return
        transcript.follow = false
        transcript.positionViewAtIndex(row, ListView.Center)
        transcript.highlightId = questionId
        clearHighlight.restart()
    }
    Timer { id: clearHighlight; interval: 1600; onTriggered: transcript.highlightId = -1 }

    Connections {
        target: backend
        function onRecordingChanged() {
            if (backend.recording && (titleField.activeFocus || contextField.activeFocus))
                page.forceActiveFocus()
            else if (!backend.recording) {
                titleField.clear()
                contextField.clear()
            }
        }
    }

    function toggle() {
        if (backend.recording)
            backend.stop()
        else
            backend.start(titleField.text, contextField.text)
    }

    Item {
        id: idle
        objectName: "idle"
        anchors.fill: parent
        visible: opacity > 0
        opacity: backend.recording ? 0 : 1
        Behavior on opacity { NumberAnimation { duration: 260 } }

        Row {
            id: wave
            anchors.bottom: parent.bottom
            anchors.horizontalCenter: parent.horizontalCenter
            anchors.bottomMargin: 28
            spacing: 5
            property real phase: 0
            NumberAnimation on phase {
                running: idle.visible && win.active
                from: 0
                to: Math.PI * 2
                duration: 5200
                loops: Animation.Infinite
            }
            Repeater {
                model: Math.floor(idle.width / 11)
                delegate: Rectangle {
                    required property int index
                    readonly property real envelope: Math.sin(Math.PI * index / Math.max(1, Math.floor(idle.width / 11) - 1))
                    width: 6
                    radius: 3
                    anchors.bottom: parent.bottom
                    height: 6 + 46 * envelope * (0.5 + 0.5 * Math.sin(wave.phase + index * 0.42)) * (0.6 + 0.4 * Math.sin(wave.phase * 2 + index * 0.13))
                    color: Qt.rgba(ui.accent.r, ui.accent.g, ui.accent.b, 0.10 + 0.14 * envelope)
                }
            }
        }

        ColumnLayout {
            anchors.centerIn: parent
            anchors.verticalCenterOffset: -24
            width: Math.min(parent.width - 64, 460)
            spacing: 14

            RecordOrb {
                objectName: "recordButton"
                Layout.alignment: Qt.AlignHCenter
                busy: backend.starting
                onClicked: page.toggle()
            }
            Label {
                Layout.fillWidth: true
                Layout.topMargin: 6
                horizontalAlignment: Text.AlignHCenter
                text: qsTr("Ready to listen")
                font.family: ui.display
                font.pixelSize: 40
                font.weight: Font.Medium
                color: ui.text
            }
            Label {
                Layout.fillWidth: true
                horizontalAlignment: Text.AlignHCenter
                wrapMode: Text.Wrap
                text: qsTr("Live transcript of your voice and of the computer's audio, sentence by sentence.")
                color: ui.muted
                font.pixelSize: 14
            }
            TextField {
                id: titleField
                objectName: "titleField"
                Layout.fillWidth: true
                Layout.topMargin: 10
                placeholderText: qsTr("Meeting title (optional)")
                Material.roundedScale: ui.radius
                Material.containerStyle: Material.Outlined
                onAccepted: page.toggle()
            }
            ScrollView {
                Layout.fillWidth: true
                Layout.preferredHeight: 84
                visible: backend.agent !== "nenhum"
                TextArea {
                    id: contextField
                    objectName: "contextField"
                    placeholderText: qsTr("Context for the assistant (optional): agenda, who is in the meeting, what you want out of it")
                    wrapMode: TextEdit.Wrap
                    Material.roundedScale: ui.radius
                    Material.containerStyle: Material.Outlined
                    Keys.onPressed: (event) => {
                        if ((event.key === Qt.Key_Return || event.key === Qt.Key_Enter) && (event.modifiers & Qt.ControlModifier)) {
                            event.accepted = true
                            page.toggle()
                        }
                    }
                }
            }
            RowLayout {
                Layout.alignment: Qt.AlignHCenter
                spacing: 10
                SourceChip {
                    glyph: "mic"
                    text: qsTr("You · microphone")
                    tone: ui.me
                    checked: true
                    enabled: false
                }
                SourceChip {
                    objectName: "systemChip"
                    glyph: "speaker"
                    text: qsTr("Others · computer audio")
                    tone: ui.others
                    checked: backend.systemAudio
                    onClicked: backend.systemAudio = !backend.systemAudio
                }
            }
            RowLayout {
                Layout.alignment: Qt.AlignHCenter
                spacing: 10
                AgentPicker {}
                ModeChip { visible: backend.agent !== "nenhum" }
            }
            Label {
                Layout.fillWidth: true
                Layout.topMargin: 6
                horizontalAlignment: Text.AlignHCenter
                text: qsTr("Press Space to start recording")
                color: ui.faint
                font.pixelSize: 12
            }
            Rectangle {
                id: notesBanner
                objectName: "notesBanner"
                Layout.fillWidth: true
                Layout.topMargin: 8
                Layout.preferredHeight: 48
                visible: backend.notesState !== "" && backend.notesDir !== "" && backend.notesDir !== page.dismissedNotes
                radius: Math.min(ui.radius * 1.5, 12)
                color: ui.surface
                border.color: backend.notesState === "failed" ? Qt.rgba(ui.danger.r, ui.danger.g, ui.danger.b, 0.5) : ui.border
                RowLayout {
                    anchors.fill: parent
                    anchors.leftMargin: 14
                    anchors.rightMargin: 6
                    spacing: 10
                    BusyIndicator { visible: backend.notesState === "writing"; running: visible; Layout.preferredWidth: 22; Layout.preferredHeight: 22 }
                    Glyph { visible: backend.notesState !== "writing"; name: "notes"; size: 16; color: backend.notesState === "failed" ? ui.danger : ui.success }
                    Label {
                        Layout.fillWidth: true
                        elide: Text.ElideRight
                        color: ui.text
                        font.pixelSize: 13
                        text: backend.notesState === "writing" && backend.notesTemplate === "flow" ? qsTr("Waiting for Wispr Flow's summary of “%1”…").arg(backend.notesTitle)
                            : backend.notesState === "writing" ? qsTr("Writing the notes of “%1”…").arg(backend.notesTitle)
                            : backend.notesState === "ready" ? qsTr("Notes of “%1” are ready").arg(backend.notesTitle)
                            : qsTr("Could not write the notes of “%1”").arg(backend.notesTitle)
                    }
                    Button {
                        visible: backend.notesState !== "writing"
                        text: backend.notesState === "failed" ? qsTr("Try again") : qsTr("Open")
                        flat: true
                        focusPolicy: Qt.NoFocus
                        Material.foreground: ui.accent
                        onClicked: {
                            if (backend.notesState === "failed") {
                                backend.writeNotes(backend.notesDir, backend.notesTemplate)
                                return
                            }
                            win.go(1)
                            backend.openMeeting(backend.notesDir)
                            page.dismissedNotes = backend.notesDir
                        }
                    }
                    IconButton { glyph: "close"; size: 28; onClicked: page.dismissedNotes = backend.notesDir }
                }
            }
        }
    }

    ColumnLayout {
        id: live
        objectName: "live"
        anchors.fill: parent
        anchors.margins: 20
        spacing: 14
        visible: opacity > 0
        opacity: backend.recording ? 1 : 0
        Behavior on opacity { NumberAnimation { duration: 260 } }

        Item {
            Layout.fillWidth: true
            Layout.preferredHeight: 84

            RowLayout {
                anchors.fill: parent
                anchors.leftMargin: 4
                anchors.rightMargin: 4
                spacing: 22

                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 4
                    RowLayout {
                        spacing: 8
                        Rectangle {
                            Layout.preferredWidth: 10
                            Layout.preferredHeight: 10
                            radius: 5
                            color: ui.danger
                            SequentialAnimation on opacity {
                                running: live.visible
                                loops: Animation.Infinite
                                NumberAnimation { to: 0.3; duration: 650; easing.type: Easing.InOutSine }
                                NumberAnimation { to: 1; duration: 650; easing.type: Easing.InOutSine }
                            }
                        }
                        Label {
                            text: qsTr("Recording")
                            color: ui.danger
                            font.pixelSize: 13
                            font.weight: Font.DemiBold
                        }
                    }
                    Label {
                        objectName: "liveTitle"
                        Layout.fillWidth: true
                        text: backend.title
                        elide: Text.ElideRight
                        font.family: ui.display
                        font.pixelSize: 34
                        font.weight: Font.Medium
                        color: ui.text
                    }
                }

                Label {
                    objectName: "timer"
                    text: Fmt.clock(backend.elapsed)
                    font.pixelSize: 30
                    font.features: { "tnum": 1 }
                    font.weight: Font.Light
                    color: ui.text
                }

                GridLayout {
                    columns: 2
                    rowSpacing: 2
                    columnSpacing: 10
                    Label { text: qsTr("You"); color: ui.muted; font.pixelSize: 12 }
                    LevelMeter { level: backend.meLevel; tone: ui.me; Layout.preferredHeight: 22 }
                    Label { text: qsTr("Others"); color: ui.muted; font.pixelSize: 12; opacity: backend.systemAudio ? 1 : 0.4 }
                    LevelMeter { level: backend.othersLevel; tone: ui.others; Layout.preferredHeight: 22; opacity: backend.systemAudio ? 1 : 0.4 }
                }

                Button {
                    id: stopButton
                    objectName: "stopButton"
                    text: qsTr("Stop")
                    focusPolicy: Qt.NoFocus
                    onClicked: backend.stop()
                    background: Rectangle {
                        implicitHeight: 40
                        radius: Math.min(ui.radius, 20)
                        color: stopButton.down ? Qt.darker(ui.danger, 1.15) : stopButton.hovered ? Qt.lighter(ui.danger, 1.08) : ui.danger
                    }
                    leftPadding: 18
                    rightPadding: 18
                    contentItem: Row {
                        spacing: 8
                        Rectangle { width: 10; height: 10; radius: 2; color: "white"; anchors.verticalCenter: parent.verticalCenter }
                        Label { text: stopButton.text; color: "white"; font.weight: Font.DemiBold; anchors.verticalCenter: parent.verticalCenter }
                    }
                }
            }
        }

        RowLayout {
            Layout.fillWidth: true
            spacing: 8
            TalkBar {
                objectName: "liveTalk"
                me: backend.liveTranscript.meSeconds
                others: backend.liveTranscript.othersSeconds
                words: backend.liveTranscript.meWords
                people: backend.liveTranscript.people
            }
            StatPill { glyph: "question"; text: qsTr("%Ln questions", "", backend.questions); tone: backend.questions > 0 ? ui.warn : ui.muted }
            PeopleRow {
                id: livePeople
                objectName: "livePeople"
                Layout.fillWidth: true
                Layout.leftMargin: 8
                people: backend.liveTranscript.people
                total: backend.liveTranscript.meSeconds + backend.liveTranscript.othersSeconds
                onRenameRequested: (person, name, number) => liveRename.ask(person, name, number)
            }
            Item { Layout.fillWidth: true; visible: !livePeople.visible }
            FindField {
                id: search
                objectName: "liveSearch"
                Layout.preferredWidth: 260
                placeholder: qsTr("Search the transcript")
                onTextChanged: backend.transcript.query = text
            }
            IconButton { glyph: "copy"; tip: qsTr("Copy the transcript"); onClicked: backend.copyLive() }
            IconButton { glyph: "folder"; tip: qsTr("Open the meeting folder"); onClicked: backend.openFolder(backend.dir) }
        }

        RowLayout {
            Layout.fillWidth: true
            Layout.fillHeight: true
            spacing: 14

        Rectangle {
            Layout.fillWidth: true
            Layout.fillHeight: true
            radius: Math.min(ui.radius * 1.5, 16)
            color: ui.sidebar
            border.color: ui.border
            clip: true

            ListView {
                id: transcript
                objectName: "transcript"
                anchors.fill: parent
                clip: true
                anchors.topMargin: 8
                anchors.bottomMargin: 8
                model: backend.transcript
                spacing: 0
                section.property: "group"
                boundsBehavior: Flickable.StopAtBounds
                ScrollBar.vertical: ScrollBar {}
                property bool follow: true
                property int highlightId: -1
                onMovementEnded: follow = atYEnd
                onCountChanged: if (follow) Qt.callLater(positionViewAtEnd)
                onContentHeightChanged: if (follow) Qt.callLater(positionViewAtEnd)
                delegate: TranscriptBubble {
                    highlighted: question && questionId === transcript.highlightId
                    onQuestionClicked: (id) => assistant.reveal(id)
                    onRenameRequested: (person, name, number) => liveRename.ask(person, name, number)
                }
                footer: Column {
                    width: ListView.view.width
                    Repeater {
                        model: [
                            { speaker: "outros", on: backend.pendingOthers && backend.systemAudio },
                            { speaker: "voce", on: backend.pendingMe }
                        ]
                        delegate: Item {
                            id: ghost
                            required property var modelData
                            readonly property bool mine: modelData.speaker === "voce"
                            readonly property color tone: mine ? ui.me : ui.others
                            objectName: "pending-" + modelData.speaker
                            width: parent.width
                            height: modelData.on && backend.transcript.query === "" && !backend.liveTranscript.writing.includes(modelData.speaker) ? 46 : 0
                            visible: height > 0
                            Rectangle {
                                anchors.verticalCenter: parent.verticalCenter
                                anchors.left: parent.left
                                anchors.leftMargin: 20
                                width: ghostRow.implicitWidth + 28
                                height: 34
                                radius: 17
                                color: "transparent"
                                border.color: Qt.rgba(ghost.tone.r, ghost.tone.g, ghost.tone.b, 0.35)
                                RowLayout {
                                    id: ghostRow
                                    anchors.centerIn: parent
                                    spacing: 8
                                    LevelMeter { level: ghost.mine ? backend.meLevel : backend.othersLevel; tone: ghost.tone; bars: 8; implicitHeight: 18 }
                                    Label {
                                        text: ghost.mine ? qsTr("You are speaking…") : qsTr("Others are speaking…")
                                        color: ui.muted
                                        font.pixelSize: 12
                                    }
                                }
                            }
                        }
                    }
                }
            }

            ColumnLayout {
                anchors.centerIn: parent
                visible: transcript.count === 0
                spacing: 10
                LevelMeter { Layout.alignment: Qt.AlignHCenter; level: page.level; bars: 24; implicitHeight: 40; tone: ui.accent }
                Label {
                    Layout.alignment: Qt.AlignHCenter
                    text: backend.transcript.query === "" ? qsTr("Listening… the first sentence shows up here.") : qsTr("Nothing matches the search.")
                    color: ui.muted
                }
            }

            Rectangle {
                anchors.horizontalCenter: parent.horizontalCenter
                anchors.bottom: parent.bottom
                anchors.bottomMargin: 14
                visible: !transcript.follow && transcript.count > 0
                width: jump.implicitWidth + 28
                height: 32
                radius: 16
                color: ui.accent
                Row {
                    id: jump
                    anchors.centerIn: parent
                    spacing: 6
                    Glyph { name: "down"; size: 14; color: ui.onAccent; anchors.verticalCenter: parent.verticalCenter }
                    Label { text: qsTr("Jump to the latest"); color: ui.onAccent; font.pixelSize: 13; font.weight: Font.DemiBold }
                }
                MouseArea {
                    anchors.fill: parent
                    cursorShape: Qt.PointingHandCursor
                    onClicked: {
                        transcript.follow = true
                        transcript.positionViewAtEnd()
                    }
                }
            }
        }

        AssistantPanel {
            id: assistant
            objectName: "assistantPanel"
            onCardPicked: (id) => page.locate(id)
            visible: backend.meetingAgent !== ""
            Layout.fillHeight: true
            Layout.preferredWidth: Math.max(320, Math.min(440, live.width * 0.38))
        }
        }
    }

    RenamePopup {
        id: liveRename
        objectName: "liveRename"
        onRenamed: (person, name) => backend.rename("", person, name)
    }
}
