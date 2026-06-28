/*
検査：

rowspan/colspan 整合
mergedInto 整合
formula 参照先存在
section 順序
*/

package tir

func (d *Document) Validate() error
func (t *Table) Validate() error
