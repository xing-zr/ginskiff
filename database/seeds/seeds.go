package seeds

import (
	"fmt"
	"reflect"
)

type Seeds struct{}

func SeedSingle(seederName string) error {
	// 获取 seeds 包的反射值
	pkg := reflect.ValueOf(Seeds{})
	methodValue := pkg.MethodByName(seederName)
	if !methodValue.IsValid() {
		return fmt.Errorf("seeder %s not found", seederName)
	}
	// 调用方法
	methodValue.Call(nil)
	return nil
}

func SeedAll() {
	// 获取 seeds 包的反射值
	pkg := reflect.ValueOf(Seeds{})
	umMethods := pkg.NumMethod()
	for i := 0; i < umMethods; i++ {
		// 获取方法的反射值
		methodValue := reflect.ValueOf(Seeds{}).Method(i)
		// 调用方法
		methodValue.Call(nil)
	}
}
