# go-linesort

`sort` 排序行谁都会，但默认是按字符串一个个字符比，`10.txt` 会排在 `2.txt` 前面，看着别扭。这个工具补了几种常用排法：

```bash
cat list.txt | go-linesort                      # 字典序
cat list.txt | go-linesort -r                   # 逆序
cat list.txt | go-linesort -u                   # 排序同时去重
cat files.txt | go-linesort -numeric            # 10 排在 2 后面（自然排序）
cat words.txt | go-linesort -len                # 按行长短排
cat mix.txt | go-linesort -ignore-case          # 不分大小写
```

## 用法

```bash
go-linesort [选项] < 文本
  -r            逆序
  -u            去重（相同行只留一个）
  -ignore-case  忽略大小写
  -len          按行长度排序
  -numeric      按行首数字自然排序（2 在 10 前面）
```

从标准输入读，结果打到标准输出。

## 几个排法怎么选

- `-numeric` 只认**行首**连续数字，用来排 `1.txt 2.txt 10.txt` 这类文件名最合适。行里夹数字但不是行首的不会参与计算。
- `-len` 长度一样时再按字典序，结果稳定不会乱跳。
- `-u` 在排序之后去重，所以得先排好才能正确合并相邻重复行。

## 当库用

`SortLines(lines, reverse, ignoreCase, unique)`、`SortByLength(lines, reverse)`、`SortNumeric(lines, reverse)` 都返回新切片，不改原数组。
