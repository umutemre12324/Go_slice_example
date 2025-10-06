# 🧮 Complement and Supplement Finder

This Go program randomly generates a set of angles (between **0° and 179°**) and calculates their **complement** and **supplement** values.

It demonstrates:
- ✅ Use of **slices** in Go  
- ⚙️ **Error handling** using the `error` type  
- 🎲 **Random number generation** (`math/rand`)  
- 🧩 Basic function structure and flow control  

---

## 📘 Description

### 🔹 `findComplement(s []int) error`
- Iterates through the given slice of angles.
- For each angle:
  - If the angle is **greater than 90°**, it returns an error:
    ```go
    errors.New("this number is bigger than 90")
    ```
  - Otherwise, it calculates the complement:
    ```
    complement = 90 - angle
    ```
  - Prints the original number and its complement.

### 🔹 `findSuplement(s []int)`
- Calculates the **supplement** of each angle:
