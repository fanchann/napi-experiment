import {addon} from "./backend/index.js" 

function main(){
    console.log("=== Skenario 1: Register user baru ===")
    registerFarda()
    
    console.log("\n=== Skenario 2: Login dengan user yang baru dibuat ===")
    loginFarda()
    
    console.log("\n=== Skenario 3: Login dengan password salah ===")
    login()
    
    console.log("\n=== Skenario 4: Data tidak valid (akan trigger error) ===")
    loginInvalid()
    
    console.log("\n=== Skenario 5: JSON parsing error ===")
    loginMalformed()
}

function registerFarda(){
    const userData = {
        username: "farda",
        password: "farda123"
    }

    try {
        const jsonResult = addon.register(JSON.stringify(userData))
        const result = JSON.parse(jsonResult)

        console.log("Register result:", result)
    } catch (error) {
        console.log("Register error:", error.message)
    }
}

function loginFarda(){
    const userData = {
        username: "farda",
        password: "farda123"
    }

    try {
        const jsonResult = addon.login(JSON.stringify(userData))
        const result = JSON.parse(jsonResult)
        
        console.log("Login result:", result)
    } catch (error) {
        console.log("Login error:", error.message)
    }
}

function login(){
    const userData = {
        username: "admin",
        password: "wrongpassword"
    }

    try {
        const jsonResult = addon.login(JSON.stringify(userData))
        const result = JSON.parse(jsonResult)

        console.log("Login result:", result)    
    } catch (error) {
        console.log("Login error:", error.message)
    }
}

// Skenario 4: Kirim data yang tidak valid (null/undefined) untuk trigger error di C++
function loginInvalid(){
    try {
        // Kirim string kosong atau null untuk memicu error
        const jsonResult = addon.login("")
        const result = JSON.parse(jsonResult)

        console.log("Login result:", result)    
    } catch (error) {
        console.log("Login Invalid error:", error.message)
    }
}

// Skenario 5: Simulasi JSON parsing error dengan memanipulasi response
function loginMalformed(){
    const userData = {
        username: "admin",
        password: "admin"
    }

    try {
        const jsonResult = addon.login(JSON.stringify(userData))
        // Tambahkan karakter invalid untuk memicu JSON parse error
        const malformedJson = jsonResult + "INVALID"
        const result = JSON.parse(malformedJson)

        console.log("Login result:", result)    
    } catch (error) {
        console.log("JSON Parse error:", error.message)
    }
}

main()