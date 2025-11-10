import {addon} from "./backend/index.js" 

function main(){
    console.log("=== Skenario Math Operations ===\n")
    
    // Skenario 1: Operasi normal
    testAdd(5, 3)
    
    // Skenario 2: Operasi dengan angka negatif
    testAdd(-10, 5)
    
    // Skenario 3: Operasi dengan tipe data salah (akan trigger error)
    testAddInvalid("abc", "def")
    
    // Skenario 4: Operasi dengan null/undefined
    testAddNull()
    
    // Skenario 5: Operasi dengan angka sangat besar
    testAddLarge()
}

function testAdd(a, b){
    try {
        const result = addon.add(a, b)
        console.log(`add(${a}, ${b}) = ${result}`)
    } catch (error) {
        console.log(`add(${a}, ${b}) error:`, error.message)
    }
}

function testAddInvalid(a, b){
    try {
        const result = addon.add(a, b)
        console.log(`add(${a}, ${b}) = ${result}`)
    } catch (error) {
        console.log(`add("${a}", "${b}") error:`, error.message)
    }
}

function testAddNull(){
    try {
        const result = addon.add(null, undefined)
        console.log(`add(null, undefined) = ${result}`)
    } catch (error) {
        console.log(`add(null, undefined) error:`, error.message)
    }
}

function testAddLarge(){
    try {
        const result = addon.add(Number.MAX_SAFE_INTEGER, 1)
        console.log(`add(MAX_SAFE_INTEGER, 1) = ${result}`)
    } catch (error) {
        console.log(`add(MAX_SAFE_INTEGER, 1) error:`, error.message)
    }
}

main()