cmake_minimum_required(VERSION 3.21)
project(soprinho LANGUAGES C CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_AUTOMOC ON)
set(CMAKE_AUTORCC ON)
if(NOT CMAKE_BUILD_TYPE)
  set(CMAKE_BUILD_TYPE Release)
endif()

find_package(Qt6 REQUIRED COMPONENTS Core Gui Network Qml Quick QuickControls2 DBus Test)

file(GLOB soprinho_sources CONFIGURE_DEPENDS src/*.cpp src/*.h)
list(REMOVE_ITEM soprinho_sources ${CMAKE_SOURCE_DIR}/src/main.cpp ${CMAKE_SOURCE_DIR}/src/gocore.cpp ${CMAKE_SOURCE_DIR}/src/gocore.h)

find_program(GO go REQUIRED)
file(GLOB_RECURSE soprinho_go_sources CONFIGURE_DEPENDS ${CMAKE_SOURCE_DIR}/cmd/soprinho/*.go ${CMAKE_SOURCE_DIR}/internal/*.go)
set(soprinho_go_dir ${CMAKE_BINARY_DIR}/go)
add_custom_command(
  OUTPUT ${soprinho_go_dir}/libsoprinho.a ${soprinho_go_dir}/libsoprinho.h
  COMMAND ${CMAKE_COMMAND} -E env CGO_ENABLED=1 ${GO} build -buildmode=c-archive -trimpath -tags netgo,osusergo
          -o ${soprinho_go_dir}/libsoprinho.a ./cmd/soprinho
  WORKING_DIRECTORY ${CMAKE_SOURCE_DIR}
  DEPENDS ${soprinho_go_sources} ${CMAKE_SOURCE_DIR}/go.mod
  COMMENT "go: core as a C archive")
add_custom_target(soprinho_go DEPENDS ${soprinho_go_dir}/libsoprinho.a)
find_package(Threads REQUIRED)
add_library(soprinho_core STATIC ${soprinho_sources})
target_include_directories(soprinho_core PUBLIC src)
target_link_libraries(soprinho_core PUBLIC
  Qt6::Core Qt6::Gui Qt6::Network Qt6::Qml Qt6::Quick Qt6::QuickControls2 Qt6::DBus)
target_compile_options(soprinho_core PUBLIC -Wall -Wextra)

add_executable(soprinho src/main.cpp src/gocore.cpp src/gocore.h src/resources.qrc)
add_dependencies(soprinho soprinho_go)
target_include_directories(soprinho PRIVATE ${soprinho_go_dir})
target_link_libraries(soprinho PRIVATE soprinho_core ${soprinho_go_dir}/libsoprinho.a Threads::Threads ${CMAKE_DL_LIBS})

enable_testing()
add_executable(soprinho_tests tests/soprinho_tests.cpp src/resources.qrc)
target_link_libraries(soprinho_tests PRIVATE soprinho_core Qt6::Test)
add_test(NAME soprinho_tests COMMAND soprinho_tests)
set_tests_properties(soprinho_tests PROPERTIES ENVIRONMENT QT_QPA_PLATFORM=offscreen)

include(GNUInstallDirs)
install(TARGETS soprinho RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR})
install(FILES share/soprinho.desktop DESTINATION ${CMAKE_INSTALL_DATADIR}/applications)
install(FILES share/soprinho.svg DESTINATION ${CMAKE_INSTALL_DATADIR}/icons/hicolor/scalable/apps)
install(FILES LICENSE DESTINATION ${CMAKE_INSTALL_DATADIR}/licenses/soprinho)
