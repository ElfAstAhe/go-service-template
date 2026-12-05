package config

import (
	"fmt"
)

// settingFactory определяет внутренний узел дерева настроек (паттерн Composite)
// для отложенной сборки параметров с учётом накопленных префиксов.
type settingFactory interface {
	// Build формирует срез итоговых параметров [Setting], применяя переданные
	// префиксы ключей конфигурации (keyPrefix) и CLI-флагов (flagPrefix).
	Build(keyPrefix, flagPrefix string) []*Setting
}

// fixedFactory представляет лист дерева настроек с заранее зафиксированным
// экземпляром [Setting], игнорирующим внешние префиксы при сборке.
type fixedFactory struct {
	setting *Setting
}

var _ settingFactory = (*fixedFactory)(nil)

// Build возвращает предварительно созданный экземпляр [Setting] без изменения
// его ключа и имени CLI-флага.
func (ff *fixedFactory) Build(_, _ string) []*Setting {
	return []*Setting{ff.setting}
}

// prefixedFactory представляет лист дерева настроек, формирующий ключ конфигурации
// и имя CLI-флага путём объединения накопленных префиксов с заданными суффиксами.
type prefixedFactory struct {
	keySuffix  string
	flagSuffix string
	defaultVal any
	usage      string
}

var _ settingFactory = (*prefixedFactory)(nil)

// Build объединяет keyPrefix с keySuffix (через ".") и flagPrefix с flagSuffix (через "-"),
// возвращая сконфигурированный экземпляр [Setting].
func (pf *prefixedFactory) Build(keyPrefix, flagPrefix string) []*Setting {
	key := joinPrefixSuffix(keyPrefix, pf.keySuffix, ".")
	flag := joinPrefixSuffix(flagPrefix, pf.flagSuffix, "-")

	return []*Setting{NewSetting(key, flag, pf.defaultVal, pf.usage)}
}

// templatedFactory представляет лист дерева настроек, использующий форматные шаблоны
// ([fmt.Sprintf]) для подстановки keyPrefix и flagPrefix в ключ, имя флага и описание параметра.
type templatedFactory struct {
	keyTemplate   string
	flagTemplate  string
	defaultVal    any
	usageTemplate string
}

var _ settingFactory = (*templatedFactory)(nil)

// Build подставляет keyPrefix и flagPrefix в соответствующие форматные шаблоны
// и возвращает сформированный экземпляр [Setting].
func (tf *templatedFactory) Build(keyPrefix, flagPrefix string) []*Setting {
	return []*Setting{
		NewSetting(
			fmt.Sprintf(tf.keyTemplate, keyPrefix),
			fmt.Sprintf(tf.flagTemplate, flagPrefix),
			tf.defaultVal,
			fmt.Sprintf(tf.usageTemplate, flagPrefix),
		),
	}
}

// subBuilderFactory представляет составной узел дерева настроек (ветвь),
// объединяющий префиксы родительского и дочернего построителей [SettingsBuilder].
type subBuilderFactory struct {
	child *SettingsBuilder
}

var _ settingFactory = (*subBuilderFactory)(nil)

// Build вычисляет составные префиксы (родительский + дочерний) и рекурсивно
// собирает все параметры вложенного [SettingsBuilder].
func (sbf *subBuilderFactory) Build(parentKeyPrefix, parentFlagPrefix string) []*Setting {
	fullKey := joinPrefixSuffix(parentKeyPrefix, sbf.child.keyPrefix, ".")
	fullFlag := joinPrefixSuffix(parentFlagPrefix, sbf.child.flagPrefix, "-")

	return sbf.child.buildWithPrefixes(fullKey, fullFlag)
}

// joinPrefixSuffix безопасно соединяет prefix и suffix через разделитель sep,
// не добавляя лишний разделитель, если одна из частей пуста.
func joinPrefixSuffix(prefix, suffix, sep string) string {
	switch {
	case prefix == "":
		return suffix
	case suffix == "":
		return prefix
	default:
		return prefix + sep + suffix
	}
}

// flatBuilderFactory представляет изолированный подузел дерева настроек,
// собирающий параметры вложенного [SettingsBuilder] с его собственными префиксами,
// игнорируя префиксы родительского построителя.
type flatBuilderFactory struct {
	builder *SettingsBuilder
}

var _ settingFactory = (*flatBuilderFactory)(nil)

// Build делегирует сборку вложенному [SettingsBuilder] без наследования родительских префиксов.
func (fbf *flatBuilderFactory) Build(_, _ string) []*Setting {
	return fbf.builder.Build()
}
