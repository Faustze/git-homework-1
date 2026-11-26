# Основные команды Git

## Как работает Git

Git нужен для хранения истории изменений проекта. Коммит хранит состояние файлов на момент его создания, автора, дату и сообщение.

Рабочая директория содержит файлы проекта, которые можно редактировать. Через `git add` изменения попадают в индекс, а через `git commit` сохраняются в репозитории.

## Настройка

```bash
git --version
git config --global user.name "Иван Иванов"
git config --global user.email "ivan@example.com"
git config --global init.defaultBranch main
git config --list
```

`--global` задаёт настройку для всех репозиториев пользователя. Без этого флага настройка применяется к текущему репозиторию.

Глобальные настройки можно посмотреть в `~/.gitconfig`, локальные в `.git/config`.

## Создание репозитория

```bash
git init
git init my-project
git clone https://github.com/user/repo.git
git clone https://github.com/user/repo.git mydir
```

`git init` создаёт репозиторий в текущей папке или в указанной. В папке `.git` хранятся данные репозитория. При её удалении локальная история пропадёт.

`git clone` скачивает существующий репозиторий вместе с историей.

## Добавление изменений и коммиты

```bash
git status
git status -s
git add file.txt
git add .
git add -A
git add -p
git commit -m "Добавил сортировку чисел"
git commit -am "Исправил подсчёт среднего"
git commit --amend
```

`git status` показывает состояние файлов, с флагом `-s` вывод короче.

У `git add` есть несколько вариантов:

- `git add .` добавляет изменения в текущей папке и её подпапках;
- `git add -A` добавляет все изменения в репозитории;
- `git add -p` позволяет выбрать отдельные участки изменений.

При создании коммита через `-am` не нужно отдельно добавлять изменённые отслеживаемые файлы. Новые неотслеживаемые файлы придётся добавить через `git add`.

Через `--amend` можно исправить последний коммит, например поменять сообщение или добавить забытый файл. Лучше делать это до отправки коммита на GitHub, так как меняется его хеш.

## История и сравнение изменений

```bash
git log
git log --oneline
git log --oneline --graph --all
git log -p task-2/main.go
git show <commit>
git diff
git diff --staged
git diff main..feature
git blame task-2/main.go
```

`git log` выводит историю коммитов, `--oneline` показывает по одному коммиту на строку, `--graph --all` позволяет увидеть историю всех веток в виде графа.

`git log -p` показывает историю с изменениями, `git show` выводит информацию об отдельном коммите. Через `git blame` можно узнать, в каком коммите была изменена конкретная строка.

Обычный `git diff` показывает изменения, которые ещё не добавлены в индекс. Перед коммитом можно проверить содержимое индекса через `git diff --staged`. Для сравнения двух веток используется `git diff main..feature`.

## Ветки

```bash
git branch              # локальные ветки
git branch -a           # все ветки, включая remote-tracking
git branch feature      # создать ветку
git switch feature      # перейти в ветку
git switch -c feature   # создать ветку и сразу перейти в неё
git switch -            # вернуться в предыдущую ветку
git branch -d feature   # удалить объединённую ветку
git branch -D feature   # удалить принудительно
git branch -m new-name  # переименовать текущую ветку
```

Для отдельной задачи удобно создавать свою ветку, чтобы не менять код в `main`. Переключаться между ветками также можно через `git checkout`.

## Merge и rebase

```bash
git merge feature
git merge --no-ff feature
git merge --abort
git rebase main
git rebase -i HEAD~3
git cherry-pick <commit>
```

`git merge feature` объединяет ветку `feature` с текущей. Флаг `--no-ff` позволяет создать merge-коммит даже если можно обойтись без него.

`git rebase main` переносит коммиты текущей ветки поверх `main`. Через `-i HEAD~3` можно изменить последние три коммита. Rebase переписывает историю, поэтому с уже отправленными общими ветками нужно быть осторожнее.

`git cherry-pick` применяет изменения из отдельного коммита.

Если при merge возник конфликт, в файле появятся примерно такие строки:

```text
<<<<<<< HEAD
текущий вариант
=======
вариант из другой ветки
>>>>>>> feature
```

Нужно оставить нужный вариант кода, удалить маркеры, затем выполнить:

```bash
git add file.txt
git commit
```

Если конфликт произошёл при rebase, вместо коммита используется `git rebase --continue`.

## Удалённый репозиторий

```bash
git remote -v
git remote add origin https://github.com/user/repo.git
git remote remove origin
git push -u origin main
git push
git push origin feature
git pull
git pull --rebase
git fetch
git push origin --delete feature
```

`git remote -v` показывает адреса удалённых репозиториев. `git remote add` добавляет адрес, `git remote remove` удаляет его.

При первом push удобно использовать `-u`, чтобы связать локальную ветку с удалённой. В дальнейшем обычно достаточно `git push`.

Разница между fetch и pull в том, что `git fetch` скачивает изменения, но не объединяет их с текущей веткой. `git pull` скачивает и объединяет изменения, а с `--rebase` использует rebase вместо merge.

Удалить ветку на GitHub можно через `git push origin --delete feature`.

## Отмена изменений

```bash
git restore file.txt
git restore --staged file.txt
git clean -fd
git reset --soft HEAD~1
git reset HEAD~1
git reset --hard HEAD~1
git revert <commit>
```

`git restore file.txt` возвращает содержимое файла к версии из индекса. С `--staged` изменения убираются из индекса, но остаются в самом файле.

Разница между вариантами reset:

- `--soft`: последний коммит отменяется, изменения остаются в индексе;
- без флага: изменения остаются в рабочей директории, но не в индексе;
- `--hard`: изменения удаляются.

Если коммит уже отправлен в общую ветку, лучше использовать `git revert`. Он отменяет изменения новым коммитом и не переписывает историю.

С `git reset --hard` и `git clean -fd` нужно быть осторожным. Последняя команда удаляет неотслеживаемые файлы и папки. Сначала можно выполнить `git clean -nd`, чтобы посмотреть, что будет удалено.

## Stash и теги

```bash
git stash
git stash -u
git stash pop
git stash list
git tag v1.0.0
git tag -a v1.0.0 -m "Релиз"
git push origin v1.0.0
git reflog
git help commit
```

Stash пригодится, если нужно переключить ветку, а делать коммит пока рано. Обычный `git stash` сохраняет изменения отслеживаемых файлов, `-u` также сохраняет неотслеживаемые. Вернуть правки можно через `git stash pop`, посмотреть список через `git stash list`.

Теги используются, например, для обозначения версий проекта. `git tag -a` создаёт тег с описанием.

`git reflog` помогает найти потерянный коммит после reset, а `git help commit` открывает справку по команде commit.

## .gitignore

В `.gitignore` можно указать файлы, которые не нужно добавлять в репозиторий. Например:

```gitignore
bin/
*.exe
*.log
.env
```

Если файл уже отслеживается, одного добавления в `.gitignore` недостаточно. Нужно убрать его из индекса через `git rm --cached file.txt`. Сам файл при этом останется в рабочей папке.

## Пример выполнения задания

```bash
git switch -c feature/task
# после внесения изменений
git status
git diff
git add .
git diff --staged
git commit -m "Выполнил задание"
git push -u origin feature/task
```

После этого на GitHub можно открыть Pull Request из `feature/task` в `main`.
