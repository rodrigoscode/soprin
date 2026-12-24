#include "gocore.h"

#include <QCoreApplication>
#include <QJsonDocument>
#include <QPointer>
#include <QProcess>
#include <QStandardPaths>
#include <QThreadPool>

extern "C" {
#include "libsoprin.h"
}

bool GoCore::host() { return soprin_host_ensure() >= 0; }

void GoCore::request(const QJsonObject &request, Reply reply) {
    const QByteArray body = QJsonDocument(request).toJson(QJsonDocument::Compact);
    QPointer<GoCore> self(this);
    QThreadPool::globalInstance()->start([self, body, reply] {
        char *raw = soprin_request(const_cast<char *>(body.constData()));
        const QJsonObject response = QJsonDocument::fromJson(QByteArray(raw)).object();
        soprin_free(raw);
        if (self)
            QMetaObject::invokeMethod(self, [reply, response] { reply(response); }, Qt::QueuedConnection);
    });
}

void GoCore::subscribe() { soprin_subscribe(&GoCore::deliver, this); }

void GoCore::runInTerminal(const QStringList &soprinArgs, Done done) {
    const QString terminal = QStandardPaths::findExecutable("xdg-terminal-exec");
    if (terminal.isEmpty()) {
        done(tr("No terminal to open: install xdg-terminal-exec, or run soprin %1 yourself").arg(soprinArgs.join(' ')));
        return;
    }
    auto *process = new QProcess(this);
    connect(process, &QProcess::finished, this, [process, done] {
        process->deleteLater();
        done({});
    });
    connect(process, &QProcess::errorOccurred, this, [process, done](QProcess::ProcessError error) {
        if (error != QProcess::FailedToStart)
            return;
        process->deleteLater();
        done(process->errorString());
    });
    process->start(terminal, QStringList{QCoreApplication::applicationFilePath()} + soprinArgs);
}

void GoCore::shutdown() { soprin_shutdown(); }

// SAFETY: Go calls this on its own thread; the JSON is copied before the call
// returns and handed to the GUI thread, where the signal is emitted.
void GoCore::deliver(void *self, const char *json) {
    auto *core = static_cast<GoCore *>(self);
    const QByteArray data(json);
    QMetaObject::invokeMethod(
        core, [core, data] { emit core->event(QJsonDocument::fromJson(data).object()); }, Qt::QueuedConnection);
}
