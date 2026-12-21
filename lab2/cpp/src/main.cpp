#include <iostream>
#include <stdexcept>
#include <string>

#include "commands.h"
#include "tasks.h"

int main(int argc, char* argv[]) {
    if (argc == 3 && std::string(argv[1]) == "--task") {
        try {
            if (!runTask(argv[2], std::cin, std::cout)) throw std::runtime_error("неизвестное задание");
        } catch (const std::exception& e) {
            std::cerr << "ERROR: " << e.what() << '\n';
            return 2;
        }
        return 0;
    }

    std::string fileName, query;
    for (int i = 1; i < argc; ++i) {
        const std::string arg = argv[i];
        if (arg == "--file" && i + 1 < argc) {
            fileName = argv[++i];
        } else if (arg == "--query") {
            while (i + 1 < argc && std::string(argv[i + 1]).rfind("--", 0) != 0) {
                if (!query.empty()) query += ' ';
                query += argv[++i];
            }
        }
    }
    while (!query.empty() && (query.front() == '\'' || query.front() == '"')) query.erase(query.begin());
    while (!query.empty() && (query.back() == '\'' || query.back() == '"')) query.pop_back();
    if (fileName.empty() || query.empty()) {
        std::cerr << "usage: dbms-cpp --task <1|3|4|5|6.1|6.2|7> OR --file <file> --query \"SETADD|SETDEL|SET_AT value\"\n";
        return 1;
    }
    try {
        std::cout << "-> " << ExecuteQuery(fileName, query) << '\n';
    } catch (const std::exception& e) {
        std::cerr << "ERROR: " << e.what() << '\n';
        return 2;
    }
    return 0;
}
