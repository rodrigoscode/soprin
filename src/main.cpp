#include <QGuiApplication>
#include <QIcon>
#include <QKeySequence>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQuickStyle>
#include <QQuickWindow>
#include <QSettings>
#include <QFile>
#include <QTimer>
#include <QUrl>
#include <memory>

#include "appearance.h"
#include "backend.h"
#include "democore.h"
#include "gocore.h"
#include "theme.h"
#include "tour.h"
#include "translator.h"

extern "C" {
#include "libsoprinho.h"
}

static int gui(int argc, char *argv[]) {
    QGuiApplication app(argc, argv);
    app.setApplicationName("soprinho");
    app.setOrganizationName("soprinho");
    app.setApplicationVersion("0.2.0");
    app.setDesktopFileName("soprinho");
    app.setWindowIcon(QIcon::fromTheme("soprinho", QIcon(":/soprinho.svg")));
    QQuickStyle::setStyle("Material");

    Translator translator;
    app.installTranslator(&translator);
    Theme theme;
    QSettings settings;
    Appearance appearance(&theme, &settings);

    const QString demo = qEnvironmentVariable("SOPRINHO_DEMO");
    GoCore go;
    DemoCore fake(demo == "recording", translator.language());
    Core *core = &fake;
    if (demo.isEmpty()) {
        core = &go;
        if (!go.host())
            qWarning("soprinho: could not open the recorder socket");
        QObject::connect(&app, &QCoreApplication::aboutToQuit, &go, &GoCore::shutdown);
    }
    Backend backend(core, &settings);

    QQmlApplicationEngine engine;
    QObject::connect(&translator, &Translator::changed, &engine, &QQmlEngine::retranslate);
    engine.rootContext()->setContextProperty("translator", &translator);
    engine.rootContext()->setContextProperty("theme", &theme);
    engine.rootContext()->setContextProperty("ui", &appearance);
    engine.rootContext()->setContextProperty("backend", &backend);
    engine.load(QUrl("qrc:/Main.qml"));
    if (engine.rootObjects().isEmpty())
        return 1;

    if (const QString shot = qEnvironmentVariable("OMARCHY_LOOK_SCREENSHOT"); !shot.isEmpty()) {
        const QStringList size = qEnvironmentVariable("OMARCHY_LOOK_SIZE").split('x');
        if (auto *window = qobject_cast<QQuickWindow *>(engine.rootObjects().constFirst()); window && size.size() == 2)
            window->resize(size[0].toInt(), size[1].toInt());
        const QStringList keys = qEnvironmentVariable("OMARCHY_LOOK_KEYS").split(' ', Qt::SkipEmptyParts);
        for (int i = 0; i < keys.size(); ++i) {
            QTimer::singleShot(800 + i * 300, &app, [&engine, key = QKeySequence(keys[i])] {
                activateShortcut(engine.rootObjects().constFirst(), key);
            });
        }
        const int delay = qEnvironmentVariableIsSet("OMARCHY_LOOK_DELAY_MS") ? qEnvironmentVariableIntValue("OMARCHY_LOOK_DELAY_MS") : 1500;
        QTimer::singleShot(800 + keys.size() * 300 + delay, &app, [&engine, shot] {
            if (auto *window = qobject_cast<QQuickWindow *>(engine.rootObjects().constFirst()))
                window->grabWindow().save(shot);
            QCoreApplication::quit();
        });
    }
    std::unique_ptr<TourPlayer> tour;
    if (const QString path = qEnvironmentVariable("SOPRINHO_TOUR"); !path.isEmpty()) {
        QFile script(path);
        if (!script.open(QIODevice::ReadOnly)) {
            qWarning("soprinho: cannot read the tour %s", qPrintable(path));
            return 1;
        }
        const Tour parsed = Tour::parse(QString::fromUtf8(script.readAll()));
        if (!parsed.error.isEmpty()) {
            qWarning("soprinho: %s: %s", qPrintable(path), qPrintable(parsed.error));
            return 1;
        }
        auto *window = qobject_cast<QQuickWindow *>(engine.rootObjects().constFirst());
        if (!window)
            return 1;
        window->resize(1280, 800);
        tour = std::make_unique<TourPlayer>(window, parsed, qEnvironmentVariable("SOPRINHO_FRAMES", "frames"), 20);
        QObject::connect(tour.get(), &TourPlayer::finished, &app, &QCoreApplication::quit);
        QTimer::singleShot(600, tour.get(), &TourPlayer::start);
    }
    return app.exec();
}

int main(int argc, char *argv[]) {
    if (argc > 1 && qstrcmp(argv[1], "open") != 0)
        return soprinho_cli(argc, argv);
    return gui(argc, argv);
}
