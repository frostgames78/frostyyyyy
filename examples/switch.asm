global _start
section .data
SYS_READ equ 0
SYS_WRITE equ 1
SYS_OPEN equ 2
SYS_CLOSE equ 3
SYS_FSTAT equ 5
SYS_MMAP equ 9
SYS_EXIT equ 60
STDOUT equ 1
O_RDONLY equ 0
O_WRONLY equ 1
O_CREAT equ 64
O_TRUNC equ 512
PROT_READ equ 1
PROT_WRITE equ 2
MAP_PRIVATE equ 2
MAP_ANON equ 32
FILE_MODE_644 equ 420
    str_0 db 70, 65, 73, 76, 58, 32, 115, 104, 111, 117, 108, 100, 32, 110, 111, 116, 32, 98, 101, 32, 49, 0
    str_1 db 80, 65, 83, 83, 58, 32, 115, 119, 105, 116, 99, 104, 32, 99, 97, 115, 101, 32, 50, 0
    str_2 db 70, 65, 73, 76, 58, 32, 115, 104, 111, 117, 108, 100, 32, 110, 111, 116, 32, 98, 101, 32, 100, 101, 102, 97, 117, 108, 116, 0
    str_3 db 70, 65, 73, 76, 58, 32, 120, 32, 105, 115, 32, 110, 111, 116, 32, 49, 48, 0
    str_4 db 80, 65, 83, 83, 58, 32, 101, 108, 115, 101, 32, 98, 114, 97, 110, 99, 104, 32, 119, 111, 114, 107, 115, 0
    str_5 db 70, 65, 73, 76, 58, 32, 120, 32, 115, 104, 111, 117, 108, 100, 32, 98, 101, 32, 52, 50, 0
    str_6 db 80, 65, 83, 83, 58, 32, 110, 101, 115, 116, 101, 100, 32, 105, 102, 47, 101, 108, 115, 101, 32, 105, 110, 32, 108, 111, 111, 112, 0
    str_7 db 70, 65, 73, 76, 58, 32, 101, 120, 112, 101, 99, 116, 101, 100, 32, 49, 52, 0
    str_8 db 80, 65, 83, 83, 58, 32, 98, 105, 116, 119, 105, 115, 101, 32, 65, 78, 68, 0
    str_9 db 70, 65, 73, 76, 58, 32, 98, 105, 116, 119, 105, 115, 101, 32, 65, 78, 68, 0
    str_10 db 80, 65, 83, 83, 58, 32, 98, 105, 116, 119, 105, 115, 101, 32, 79, 82, 0
    str_11 db 70, 65, 73, 76, 58, 32, 98, 105, 116, 119, 105, 115, 101, 32, 79, 82, 0
    str_12 db 80, 65, 83, 83, 58, 32, 98, 105, 116, 119, 105, 115, 101, 32, 88, 79, 82, 0
    str_13 db 70, 65, 73, 76, 58, 32, 98, 105, 116, 119, 105, 115, 101, 32, 88, 79, 82, 0
    str_14 db 80, 65, 83, 83, 58, 32, 108, 101, 102, 116, 32, 115, 104, 105, 102, 116, 0
    str_15 db 70, 65, 73, 76, 58, 32, 108, 101, 102, 116, 32, 115, 104, 105, 102, 116, 0
    str_16 db 80, 65, 83, 83, 58, 32, 115, 116, 114, 117, 99, 116, 32, 102, 105, 101, 108, 100, 32, 97, 99, 99, 101, 115, 115, 0
    str_17 db 70, 65, 73, 76, 58, 32, 115, 116, 114, 117, 99, 116, 32, 102, 105, 101, 108, 100, 32, 97, 99, 99, 101, 115, 115, 0
    str_18 db 80, 65, 83, 83, 58, 32, 115, 116, 114, 117, 99, 116, 32, 102, 105, 101, 108, 100, 32, 97, 115, 115, 105, 103, 110, 0
    str_19 db 70, 65, 73, 76, 58, 32, 115, 116, 114, 117, 99, 116, 32, 102, 105, 101, 108, 100, 32, 97, 115, 115, 105, 103, 110, 0
    str_20 db 70, 65, 73, 76, 58, 32, 115, 104, 111, 117, 108, 100, 32, 110, 111, 116, 32, 109, 97, 116, 99, 104, 32, 49, 0
    str_21 db 70, 65, 73, 76, 58, 32, 115, 104, 111, 117, 108, 100, 32, 110, 111, 116, 32, 109, 97, 116, 99, 104, 32, 50, 0
    str_22 db 80, 65, 83, 83, 58, 32, 115, 119, 105, 116, 99, 104, 32, 100, 101, 102, 97, 117, 108, 116, 32, 99, 97, 115, 101, 0
    str_23 db 80, 65, 83, 83, 58, 32, 116, 114, 117, 101, 32, 61, 61, 32, 49, 0
    str_24 db 70, 65, 73, 76, 58, 32, 116, 114, 117, 101, 32, 33, 61, 32, 49, 0
    str_25 db 80, 65, 83, 83, 58, 32, 102, 97, 108, 115, 101, 32, 61, 61, 32, 48, 0
    str_26 db 70, 65, 73, 76, 58, 32, 102, 97, 108, 115, 101, 32, 33, 61, 32, 48, 0
    str_27 db 61, 61, 61, 32, 70, 114, 111, 115, 116, 121, 121, 121, 32, 67, 111, 109, 112, 105, 108, 101, 114, 32, 84, 101, 115, 116, 32, 83, 117, 105, 116, 101, 32, 61, 61, 61, 0
    str_28 db 61, 61, 61, 32, 65, 108, 108, 32, 116, 101, 115, 116, 115, 32, 99, 111, 109, 112, 108, 101, 116, 101, 32, 61, 61, 61, 0

section .text
_start:
    mov r12, rsp
    push rbp
    mov rbp, rsp
    sub rsp, 4096
    ; --- struct definition: Point ---
    ; --- standalone call ---
    ; --- call main ---
    call main
    ; --- exit ---
    mov rsp, rbp
    pop rbp
    mov rax, SYS_EXIT
    mov rdi, 0
    syscall

test_switch:
    push rbp
    mov rbp, rsp
    sub rsp, 256
    ; --- let val ---
    mov rax, 2
    mov qword [rbp - 8], rax
    ; --- switch ---
    mov rax, [rbp - 8]
    push rax
.switch_1_case_1:
    mov rax, 1
    pop rbx
    push rbx
    cmp rax, rbx
    jne .switch_1_case_2
    ; --- print() ---
    mov rax, str_0
    call print_string
    jmp .switch_1_end
.switch_1_case_2:
    mov rax, 2
    pop rbx
    push rbx
    cmp rax, rbx
    jne .switch_1_case_3
    ; --- print() ---
    mov rax, str_1
    call print_string
    jmp .switch_1_end
.switch_1_case_3:
    ; default case
    ; --- print() ---
    mov rax, str_2
    call print_string
.switch_1_end:
    pop rax
    ; --- return ---
    mov rax, 0
    mov rsp, rbp
    pop rbp
    ret
    mov rsp, rbp
    pop rbp
    ret

test_else:
    push rbp
    mov rbp, rsp
    sub rsp, 256
    ; --- let x ---
    mov rax, 42
    mov qword [rbp - 8], rax
    ; --- if ---
    mov rax, [rbp - 8]
    push rax
    mov rax, 10
    mov rbx, rax
    pop rax
    cmp rax, rbx
    sete al
    movzx rax, al
    cmp rax, 0
    je .if_else_2
    ; --- print() ---
    mov rax, str_3
    call print_string
    jmp .if_end_2
.if_else_2:
    ; --- if ---
    mov rax, [rbp - 8]
    push rax
    mov rax, 42
    mov rbx, rax
    pop rax
    cmp rax, rbx
    sete al
    movzx rax, al
    cmp rax, 0
    je .if_else_3
    ; --- print() ---
    mov rax, str_4
    call print_string
    jmp .if_end_3
.if_else_3:
    ; --- print() ---
    mov rax, str_5
    call print_string
.if_end_3:
.if_end_2:
    ; --- return ---
    mov rax, 0
    mov rsp, rbp
    pop rbp
    ret
    mov rsp, rbp
    pop rbp
    ret

test_nested:
    push rbp
    mov rbp, rsp
    sub rsp, 256
    ; --- let i ---
    mov rax, 0
    mov qword [rbp - 8], rax
    ; --- let count ---
    mov rax, 0
    mov qword [rbp - 16], rax
.while_start_4:
    mov rax, [rbp - 8]
    push rax
    mov rax, 5
    mov rbx, rax
    pop rax
    cmp rax, rbx
    setl al
    movzx rax, al
    cmp rax, 0
    je .while_end_4
    ; --- if ---
    mov rax, [rbp - 8]
    push rax
    mov rax, 0
    mov rbx, rax
    pop rax
    cmp rax, rbx
    sete al
    movzx rax, al
    cmp rax, 0
    je .if_else_5
    ; --- reassign count ---
    mov rax, [rbp - 16]
    push rax
    mov rax, 10
    mov rbx, rax
    pop rax
    add rax, rbx
    mov qword [rbp - 16], rax
    jmp .if_end_5
.if_else_5:
    ; --- reassign count ---
    mov rax, [rbp - 16]
    push rax
    mov rax, 1
    mov rbx, rax
    pop rax
    add rax, rbx
    mov qword [rbp - 16], rax
.if_end_5:
    ; --- reassign i ---
    mov rax, [rbp - 8]
    push rax
    mov rax, 1
    mov rbx, rax
    pop rax
    add rax, rbx
    mov qword [rbp - 8], rax
    jmp .while_start_4
.while_end_4:
    ; --- if ---
    mov rax, [rbp - 16]
    push rax
    mov rax, 14
    mov rbx, rax
    pop rax
    cmp rax, rbx
    sete al
    movzx rax, al
    cmp rax, 0
    je .if_else_6
    ; --- print() ---
    mov rax, str_6
    call print_string
    jmp .if_end_6
.if_else_6:
    ; --- print() ---
    mov rax, str_7
    call print_string
.if_end_6:
    ; --- return ---
    mov rax, 0
    mov rsp, rbp
    pop rbp
    ret
    mov rsp, rbp
    pop rbp
    ret

test_bitwise:
    push rbp
    mov rbp, rsp
    sub rsp, 256
    ; --- let a ---
    mov rax, 5
    mov qword [rbp - 8], rax
    ; --- let b ---
    mov rax, 3
    mov qword [rbp - 16], rax
    ; --- let and_result ---
    mov rax, [rbp - 8]
    push rax
    mov rax, [rbp - 16]
    mov rbx, rax
    pop rax
    and rax, rbx
    mov qword [rbp - 24], rax
    ; --- let or_result ---
    mov rax, [rbp - 8]
    push rax
    mov rax, [rbp - 16]
    mov rbx, rax
    pop rax
    or rax, rbx
    mov qword [rbp - 32], rax
    ; --- let xor_result ---
    mov rax, [rbp - 8]
    push rax
    mov rax, [rbp - 16]
    mov rbx, rax
    pop rax
    xor rax, rbx
    mov qword [rbp - 40], rax
    ; --- let shift_left ---
    mov rax, 1
    push rax
    mov rax, 3
    mov rbx, rax
    pop rax
    mov rcx, rbx
    shl rax, cl
    mov qword [rbp - 48], rax
    ; --- if ---
    mov rax, [rbp - 24]
    push rax
    mov rax, 1
    mov rbx, rax
    pop rax
    cmp rax, rbx
    sete al
    movzx rax, al
    cmp rax, 0
    je .if_else_7
    ; --- print() ---
    mov rax, str_8
    call print_string
    jmp .if_end_7
.if_else_7:
    ; --- print() ---
    mov rax, str_9
    call print_string
.if_end_7:
    ; --- if ---
    mov rax, [rbp - 32]
    push rax
    mov rax, 7
    mov rbx, rax
    pop rax
    cmp rax, rbx
    sete al
    movzx rax, al
    cmp rax, 0
    je .if_else_8
    ; --- print() ---
    mov rax, str_10
    call print_string
    jmp .if_end_8
.if_else_8:
    ; --- print() ---
    mov rax, str_11
    call print_string
.if_end_8:
    ; --- if ---
    mov rax, [rbp - 40]
    push rax
    mov rax, 6
    mov rbx, rax
    pop rax
    cmp rax, rbx
    sete al
    movzx rax, al
    cmp rax, 0
    je .if_else_9
    ; --- print() ---
    mov rax, str_12
    call print_string
    jmp .if_end_9
.if_else_9:
    ; --- print() ---
    mov rax, str_13
    call print_string
.if_end_9:
    ; --- if ---
    mov rax, [rbp - 48]
    push rax
    mov rax, 8
    mov rbx, rax
    pop rax
    cmp rax, rbx
    sete al
    movzx rax, al
    cmp rax, 0
    je .if_else_10
    ; --- print() ---
    mov rax, str_14
    call print_string
    jmp .if_end_10
.if_else_10:
    ; --- print() ---
    mov rax, str_15
    call print_string
.if_end_10:
    ; --- return ---
    mov rax, 0
    mov rsp, rbp
    pop rbp
    ret
    mov rsp, rbp
    pop rbp
    ret

Point:
    push rbp
    mov rbp, rsp
    push rdi
    push rsi
    push rdx
    push rcx
    push r8
    push r9
    mov rdi, 24
    call alloc_mem
    pop r9
    pop r8
    pop rcx
    pop rdx
    pop rsi
    pop rdi
    mov [rax + 0], rdi
    mov [rax + 8], rsi
    mov [rax + 16], rdx
    mov rsp, rbp
    pop rbp
    ret

test_struct:
    push rbp
    mov rbp, rsp
    sub rsp, 256
    ; --- let p ---
    ; --- call Point ---
    mov rax, 10
    push rax
    mov rax, 20
    push rax
    mov rax, 30
    push rax
    pop rdx
    pop rsi
    pop rdi
    call Point
    mov qword [rbp - 8], rax
    ; --- if ---
    mov rax, [rbp - 8]
    mov rax, [rax + 0]
    push rax
    mov rax, 10
    mov rbx, rax
    pop rax
    cmp rax, rbx
    sete al
    movzx rax, al
    cmp rax, 0
    je .if_else_11
    ; --- print() ---
    mov rax, str_16
    call print_string
    jmp .if_end_11
.if_else_11:
    ; --- print() ---
    mov rax, str_17
    call print_string
.if_end_11:
    ; --- property assign ---
    mov rax, 99
    push rax
    mov rax, [rbp - 8]
    pop rcx
    mov qword [rax + 8], rcx
    ; --- if ---
    mov rax, [rbp - 8]
    mov rax, [rax + 8]
    push rax
    mov rax, 99
    mov rbx, rax
    pop rax
    cmp rax, rbx
    sete al
    movzx rax, al
    cmp rax, 0
    je .if_else_12
    ; --- print() ---
    mov rax, str_18
    call print_string
    jmp .if_end_12
.if_else_12:
    ; --- print() ---
    mov rax, str_19
    call print_string
.if_end_12:
    ; --- return ---
    mov rax, 0
    mov rsp, rbp
    pop rbp
    ret
    mov rsp, rbp
    pop rbp
    ret

test_switch_default:
    push rbp
    mov rbp, rsp
    sub rsp, 256
    ; --- let val ---
    mov rax, 999
    mov qword [rbp - 8], rax
    ; --- switch ---
    mov rax, [rbp - 8]
    push rax
.switch_13_case_1:
    mov rax, 1
    pop rbx
    push rbx
    cmp rax, rbx
    jne .switch_13_case_2
    ; --- print() ---
    mov rax, str_20
    call print_string
    jmp .switch_13_end
.switch_13_case_2:
    mov rax, 2
    pop rbx
    push rbx
    cmp rax, rbx
    jne .switch_13_case_3
    ; --- print() ---
    mov rax, str_21
    call print_string
    jmp .switch_13_end
.switch_13_case_3:
    ; default case
    ; --- print() ---
    mov rax, str_22
    call print_string
.switch_13_end:
    pop rax
    ; --- return ---
    mov rax, 0
    mov rsp, rbp
    pop rbp
    ret
    mov rsp, rbp
    pop rbp
    ret

test_booleans:
    push rbp
    mov rbp, rsp
    sub rsp, 256
    ; --- let t ---
    mov rax, 1
    mov qword [rbp - 8], rax
    ; --- let f ---
    mov rax, 0
    mov qword [rbp - 16], rax
    ; --- if ---
    mov rax, [rbp - 8]
    push rax
    mov rax, 1
    mov rbx, rax
    pop rax
    cmp rax, rbx
    sete al
    movzx rax, al
    cmp rax, 0
    je .if_else_14
    ; --- print() ---
    mov rax, str_23
    call print_string
    jmp .if_end_14
.if_else_14:
    ; --- print() ---
    mov rax, str_24
    call print_string
.if_end_14:
    ; --- if ---
    mov rax, [rbp - 16]
    push rax
    mov rax, 0
    mov rbx, rax
    pop rax
    cmp rax, rbx
    sete al
    movzx rax, al
    cmp rax, 0
    je .if_else_15
    ; --- print() ---
    mov rax, str_25
    call print_string
    jmp .if_end_15
.if_else_15:
    ; --- print() ---
    mov rax, str_26
    call print_string
.if_end_15:
    ; --- return ---
    mov rax, 0
    mov rsp, rbp
    pop rbp
    ret
    mov rsp, rbp
    pop rbp
    ret

main:
    push rbp
    mov rbp, rsp
    sub rsp, 256
    ; --- print() ---
    mov rax, str_27
    call print_string
    ; --- standalone call ---
    ; --- call test_switch ---
    call test_switch
    ; --- standalone call ---
    ; --- call test_else ---
    call test_else
    ; --- standalone call ---
    ; --- call test_nested ---
    call test_nested
    ; --- standalone call ---
    ; --- call test_bitwise ---
    call test_bitwise
    ; --- standalone call ---
    ; --- call test_struct ---
    call test_struct
    ; --- standalone call ---
    ; --- call test_switch_default ---
    call test_switch_default
    ; --- standalone call ---
    ; --- call test_booleans ---
    call test_booleans
    ; --- print() ---
    mov rax, str_28
    call print_string
    ; --- return ---
    mov rax, 0
    mov rsp, rbp
    pop rbp
    ret
    mov rsp, rbp
    pop rbp
    ret
; --- FROSTYYY STANDARD LIBRARY ---
print_string:
print_str:
    mov rsi, rax
    mov rdx, 0
.len_loop:
    cmp byte [rsi + rdx], 0
    je .len_done
    inc rdx
    jmp .len_loop
.len_done:
    mov rdi, STDOUT
    mov rax, SYS_WRITE
    syscall
    push 10
    mov rsi, rsp
    mov rdx, 1
    mov rax, SYS_WRITE
    syscall
    pop rax
    ret
sub_string:
    push rdi
    push rsi
    push rdx
    mov rdi, rdx
    sub rdi, rsi
    add rdi, 2
    cmp rdi, 0
    jg .alloc
    mov rdi, 1
.alloc:
    call alloc_mem
    mov r8, rax
    pop rdx
    pop rsi
    pop r10
    mov rcx, 0
.sub_loop:
    mov r9, rsi
    add r9, rcx
    cmp r9, rdx
    jg .sub_done
    mov al, byte [r10 + r9]
    mov byte [r8 + rcx], al
    inc rcx
    jmp .sub_loop
.sub_done:
    mov byte [r8 + rcx], 0
    mov rax, r8
    ret
print_int:
    mov r8, rsp
    dec rsp
    mov byte [rsp], 10
    mov rbx, 10
    test rax, rax
    jnz .itoa_loop
    dec rsp
    mov byte [rsp], 48
    jmp .itoa_done
.itoa_loop:
    xor rdx, rdx
    div rbx
    add dl, 48
    dec rsp
    mov [rsp], dl
    test rax, rax
    jnz .itoa_loop
.itoa_done:
    mov rdi, STDOUT
    mov rsi, rsp
    mov rdx, r8
    sub rdx, rsp
    mov rax, SYS_WRITE
    syscall
    mov rsp, r8
    ret
alloc_mem:
    add rdi, 7
    and rdi, -8
    mov rax, [rel arena_ptr]
    test rax, rax
    jz .alloc_new_arena
    mov rcx, rax
    add rcx, rdi
    cmp rcx, [rel arena_end]
    jg .alloc_new_arena
    mov [rel arena_ptr], rcx
    ret
.alloc_new_arena:
    push rdi
    mov rsi, 1048576
    cmp rdi, rsi
    cmovg rsi, rdi
    push rsi
    mov rax, SYS_MMAP
    mov rdi, 0
    mov rdx, PROT_READ | PROT_WRITE
    mov r10, MAP_PRIVATE | MAP_ANON
    mov r8, -1
    mov r9, 0
    syscall
    pop rsi
    pop rdi
    cmp rax, 0
    jl .mmap_error
    mov rcx, rax
    add rcx, rdi
    mov [rel arena_ptr], rcx
    lea rcx, [rax + rsi]
    mov [rel arena_end], rcx
    ret
.mmap_error:
    mov rax, SYS_EXIT
    mov rdi, 1
    syscall
free_mem:
    ret
readFile:
    push rbp
    mov rbp, rsp
    push rdi
    mov rax, SYS_OPEN
    mov rdi, [rbp - 8]
    mov rsi, O_RDONLY
    mov rdx, 0
    syscall
    cmp rax, 0
    jl .read_error
    mov r8, rax
    sub rsp, 144
    mov rax, SYS_FSTAT
    mov rdi, r8
    mov rsi, rsp
    syscall
    mov r10, [rsp + 48]
    add r10, 1
    add rsp, 144
    mov rdi, r10
    push r8
    push r10
    call alloc_mem
    pop r10
    pop r8
    mov r9, rax
    mov rax, SYS_READ
    mov rdi, r8
    mov rsi, r9
    mov rdx, r10
    dec rdx
    syscall
    mov byte [r9 + rax], 0
    mov rax, SYS_CLOSE
    mov rdi, r8
    syscall
    mov rax, r9
    mov rsp, rbp
    pop rbp
    ret
.read_error:
    mov rax, 0
    mov rsp, rbp
    pop rbp
    ret
writeFile:
    push rbp
    mov rbp, rsp
    push rdi
    push rsi
    mov rbx, rsi
    xor rdx, rdx
.strlen_loop:
    cmp byte [rbx + rdx], 0
    je .strlen_done
    inc rdx
    jmp .strlen_loop
.strlen_done:
    push rdx
    mov rax, SYS_OPEN
    mov rdi, [rbp - 8]
    mov rsi, O_WRONLY | O_CREAT | O_TRUNC
    mov rdx, FILE_MODE_644
    syscall
    cmp rax, 0
    jl .write_error
    mov r8, rax
    mov rax, SYS_WRITE
    mov rdi, r8
    mov rsi, [rbp - 16]
    mov rdx, [rbp - 24]
    syscall
    mov rax, SYS_CLOSE
    mov rdi, r8
    syscall
.write_error:
    mov rsp, rbp
    pop rbp
    ret
getArg:
    mov rax, [r12]
    cmp rdi, rax
    jge .get_arg_none
    mov rax, r12
    add rax, 8
    mov rcx, rdi
    shl rcx, 3
    add rax, rcx
    mov rax, [rax]
    ret
.get_arg_none:
    mov rax, 0
    ret

section .bss
    arena_ptr resq 1
    arena_end resq 1
