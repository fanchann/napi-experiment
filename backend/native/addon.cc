#include <napi.h>
#include "libcalc.h"
extern "C"{

}


Napi::Value AddWrapped(const Napi::CallbackInfo& info) {
  Napi::Env env = info.Env();

  if (info.Length() != 2 || !info[0].IsNumber() || !info[1].IsNumber()) {
    Napi::TypeError::New(env, "Expected two numbers").ThrowAsJavaScriptException();
    return env.Null();
  }

  int32_t a = info[0].As<Napi::Number>().Int32Value();
  int32_t b = info[1].As<Napi::Number>().Int32Value();
  int32_t res = Add(a, b);

  return Napi::Number::New(env, res);
}

Napi::Value MulWrapped(const Napi::CallbackInfo& info) {
  Napi::Env env = info.Env();

  if (info.Length() != 2 || !info[0].IsNumber() || !info[1].IsNumber()) {
    Napi::TypeError::New(env, "Expected two numbers").ThrowAsJavaScriptException();
    return env.Null();
  }

  int32_t a = info[0].As<Napi::Number>().Int32Value();
  int32_t b = info[1].As<Napi::Number>().Int32Value();
  int32_t res = Mul(a, b);

  return Napi::Number::New(env, res);
}

Napi::Value DivWrapped(const Napi::CallbackInfo& info) {
  Napi::Env env = info.Env();

  if (info.Length() != 2 || !info[0].IsNumber() || !info[1].IsNumber()) {
    Napi::TypeError::New(env, "Expected two numbers").ThrowAsJavaScriptException();
    return env.Null();
  }

  int32_t a = info[0].As<Napi::Number>().Int32Value();
  int32_t b = info[1].As<Napi::Number>().Int32Value();
  int32_t res = Div(a, b);

  return Napi::Number::New(env, res);
}

Napi::Value SubWrapped(const Napi::CallbackInfo& info) {
  Napi::Env env = info.Env();

  if (info.Length() != 2 || !info[0].IsNumber() || !info[1].IsNumber()) {
    Napi::TypeError::New(env, "Expected two numbers").ThrowAsJavaScriptException();
    return env.Null();
  }

  int32_t a = info[0].As<Napi::Number>().Int32Value();
  int32_t b = info[1].As<Napi::Number>().Int32Value();
  int32_t res = Sub(a, b);

  return Napi::Number::New(env, res);
}

Napi::Value ModWrapped(const Napi::CallbackInfo& info) {
  Napi::Env env = info.Env();

  if (info.Length() != 2 || !info[0].IsNumber() || !info[1].IsNumber()) {
    Napi::TypeError::New(env, "Expected two numbers").ThrowAsJavaScriptException();
    return env.Null();
  }

  int32_t a = info[0].As<Napi::Number>().Int32Value();
  int32_t b = info[1].As<Napi::Number>().Int32Value();
  int32_t res = Mod(a, b);

  return Napi::Number::New(env, res);
}

Napi::Value LoginWrapped(const Napi::CallbackInfo& info) {
  Napi::Env env = info.Env();

  if (info.Length() != 1 || !info[0].IsString()) {
    Napi::TypeError::New(env, "Expected JSON string").ThrowAsJavaScriptException();
    return env.Null();
  }

  std::string jsonRequest = info[0].As<Napi::String>().Utf8Value();
  
  char* jsonResponse = Login(const_cast<char*>(jsonRequest.c_str()));
  std::string response(jsonResponse);
  
  FreeString(jsonResponse);
  
  return Napi::String::New(env, response);
}

Napi::Value RegisterWrapped(const Napi::CallbackInfo& info) {
  Napi::Env env = info.Env();

  if (info.Length() != 1 || !info[0].IsString()) {
    Napi::TypeError::New(env, "Expected JSON string").ThrowAsJavaScriptException();
    return env.Null();
  }

  std::string jsonRequest = info[0].As<Napi::String>().Utf8Value();
  
  char* jsonResponse = Register(const_cast<char*>(jsonRequest.c_str()));
  std::string response(jsonResponse);
  
  FreeString(jsonResponse);
  
  return Napi::String::New(env, response);
}

Napi::Object Init(Napi::Env env, Napi::Object exports) {
  // math
  exports.Set("add", Napi::Function::New(env, AddWrapped));
  exports.Set("mul", Napi::Function::New(env, MulWrapped));
  exports.Set("div", Napi::Function::New(env, DivWrapped));
  exports.Set("sub", Napi::Function::New(env, SubWrapped));
  exports.Set("mod", Napi::Function::New(env, ModWrapped));

  // auth
  exports.Set("login", Napi::Function::New(env, LoginWrapped));
  exports.Set("register", Napi::Function::New(env, RegisterWrapped));


  return exports;
}

NODE_API_MODULE(addon, Init)
