#pragma once

#include "core.h"

class GoCore : public Core {
    Q_OBJECT

public:
    explicit GoCore(QObject *parent = nullptr) : Core(parent) {}

    bool host();
    void request(const QJsonObject &request, Reply reply) override;
    void subscribe() override;
    void runInTerminal(const QStringList &soprinhoArgs, Done done) override;
    void shutdown();

private:
    static void deliver(void *self, const char *json);
};
