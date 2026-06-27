# EOSP XX / Hyper Programming language

**Enclouded Operating System Project** implies not only having a kernel and infrastructure but it's own development platform. For that purpose the Hyper was started.

**XX** - the programming language name

**XXC** - XX Compiler

**Hyper** - the development platform consisting of XXC, stdlib, toolchain for working with the language; which is responsible not only for compiling and building but for the whole workflow while working on projects

The core philosophy of it is to be:
1) enough low level to be able to perform same purpose as C/C++ do in context of performance and no computational overhead
2) not enough low level to have same core problem: *even having advanced instrument for memory management we're still making same mistakes as 20-30 years ago
3) enough cloud-integrated and flexible to compete with languages as Golang in this niche

Unlike C++, modules are laid in the foundation of Hyper

To not overcomplicate it the compiler is considered to produce stable C  source-code on its output to be compiler with classic time-proven compilers as GCC/Clang

## Roadmap

- [x] Hello world parsing
- [x] Hello world execution on interpreter
- [ ] Hello world execution on compiled binary (xx -> c translation)
- [ ] Definition of standards
- [ ] Working prototype
- [ ] Bootstrapped compiler
- [ ] 1.0 release

## Hello world

```cpp

import std.io;

void main() {
    io.print("hello world");
}

```

## License and supervision

The project is under MIT License since its development started in 2026.

The project is maintained and governed by TapeGW (www.tapegw.com) which is based in Ukraine. 

Copyright (c) 2026 TapeGW LLC.

The project is not intended for solely internal purposes inside TapeGW and its infrastructure so open for any external contributions. All the software provided "as-is", without warrant of any kind.

