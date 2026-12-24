cmake_minimum_required(VERSION 3.21)
project(soprin LANGUAGES C CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_AUTOMOC ON)
set(CMAKE_AUTORCC ON)
if(NOT CMAKE_BUILD_TYPE)
  set(CMAKE_BUILD_TYPE Release)
endif()

find_package(Qt6 REQUIRED COMPONENTS Core Gui Network Qml Quick QuickControls2 DBus Test)

file(GLOB soprin_sources CONFIGURE_DEPENDS src/*.cpp src/*.h)
list(REMOVE_ITEM soprin_sources ${CMAKE_SOURCE_DIR}/src/main.cpp ${CMAKE_SOURCE_DIR}/src/gocore.cpp ${CMAKE_SOURCE_DIR}/src/gocore.h)

find_program(GO go REQUIRED)
file(GLOB_RECURSE soprin_go_sources CONFIGURE_DEPENDS ${CMAKE_SOURCE_DIR}/cmd/soprin/*.go ${CMAKE_SOURCE_DIR}/internal/*.go)
set(soprin_go_dir ${CMAKE_BINARY_DIR}/go)
add_custom_command(
  OUTPUT ${soprin_go_dir}/libsoprin.a ${soprin_go_dir}/libsoprin.h
  COMMAND ${CMAKE_COMMAND} -E env CGO_ENABLED=1 ${GO} build -buildmode=c-archive -trimpath -tags netgo,osusergo
          -o ${soprin_go_dir}/libsoprin.a ./cmd/soprin
  WORKING_DIRECTORY ${CMAKE_SOURCE_DIR}
  DEPENDS ${soprin_go_sources} ${CMAKE_SOURCE_DIR}/go.mod
  COMMENT "go: core as a C archive")
add_custom_target(soprin_go DEPENDS ${soprin_go_dir}/libsoprin.a)
find_package(Threads REQUIRED)
add_library(soprin_core STATIC ${soprin_sources})
target_include_directories(soprin_core PUBLIC src)
target_link_libraries(soprin_core PUBLIC
  Qt6::Core Qt6::Gui Qt6::Network Qt6::Qml Qt6::Quick Qt6::QuickControls2 Qt6::DBus)
target_compile_options(soprin_core PUBLIC -Wall -Wextra)

add_executable(soprin src/main.cpp src/gocore.cpp src/gocore.h src/resources.qrc)
add_dependencies(soprin soprin_go)
target_include_directories(soprin PRIVATE ${soprin_go_dir})
target_link_libraries(soprin PRIVATE soprin_core ${soprin_go_dir}/libsoprin.a Threads::Threads ${CMAKE_DL_LIBS})

enable_testing()
add_executable(soprin_tests tests/soprin_tests.cpp src/resources.qrc)
target_link_libraries(soprin_tests PRIVATE soprin_core Qt6::Test)
add_test(NAME soprin_tests COMMAND soprin_tests)
set_tests_properties(soprin_tests PROPERTIES ENVIRONMENT QT_QPA_PLATFORM=offscreen)

include(GNUInstallDirs)
install(TARGETS soprin RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR})
install(FILES share/soprin.desktop DESTINATION ${CMAKE_INSTALL_DATADIR}/applications)
install(FILES share/soprin.svg DESTINATION ${CMAKE_INSTALL_DATADIR}/icons/hicolor/scalable/apps)
install(FILES LICENSE DESTINATION ${CMAKE_INSTALL_DATADIR}/licenses/soprin)
