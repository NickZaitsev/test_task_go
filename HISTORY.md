Тестовое задание на позицию junior backend разработчика


1. Описание задачи


Суть задачи
Реализовать фичу в уже существующем проекте. 





Описание существующего проекта
Существует медицинская информационная система, включающая в себя несколько модулей.

Вам дается исходный код проекта, который представляет собой API модуля трекера задач. В нём уже реализованы возможности создания, редактирования, удаления и просмотра задач (получение задачи по ID и получение списка задач). 

Через этот модуль врачи могут ставить себе рабочие задачи: провести операцию, связаться с клиентом, сделать обход пациентов и так далее.



Концептуальное изображение формы для создания задачи

Концептуальное изображение формы для создания задачи


Исходный код модуля трекера задач - https://github.com/medods/test-task-for-junior-backend-developer.





Что нужно сделать?
Задача: добавить возможность задавать настройки периодичности задачи.



Описание: 

Многие задачи для персонала периодические. Кому-то необходимо выполнять ежедневный обзвон пациентов, кто-то по чётным дням занимается формированием отчетности, а кто-то проводит еженедельные инвентаризации. 

Необходимо дать возможность пользователю определять периодичность задачи и сделать так, чтобы задачи в трекере создавались с учетом этих настроек.

Типы задач по периодичности:

ежедневные (каждый n-й день),

ежемесячные - задачи на каждое определенное число месяца (от 1 до 30),

на конкретные даты — задачи создаются только на указанные даты,

четные/нечетные дни месяца - задачи создаются либо только на четные числа, либо только на нечетные.



Концептуальный пример реализованной фичи (не воспринимать как четкое описание результата)

Концептуальный пример реализованной фичи (не воспринимать как четкое описание результата)


⚠️ Ваша задача — не просто написать код, а реализовать фичу, которая закроет потребности клиента. 

Подумайте, как это сделать наилучшим образом. Продумайте все возможные варианты использования и реализуйте ваше решение так, как считаете нужным/правильным.





2. Результат
В качестве результата пришлите ссылку на репозиторий с выполненным тестовым заданием.



Важно!  ⚠️
В репозитории обязательно должен присутствовать файл HISTORY.md с экспортированными историями бесед с LLM’ками.
Без этого файла - тестовое проверяться не будет.





Комментарии к заданию
В этом задании мы намеренно не детализируем все требования до уровня пошагового ТЗ.
Нам важно увидеть, как вы самостоятельно спроектируете решение: какие сценарии учтёте, какие ограничения заложите и как обоснуете свои решения.

Вы можете и должны делать разумные предположения там, где требования не определены явно. Такие предположения нужно коротко описать в README.md.



Что мы хотим оценить

 умение работать с существующим кодом; 

 умение проектировать новую функциональность; 

 качество принятых технических решений; 

 внимание к граничным случаям; 

 ясность оформления и аргументации.



ℹ️ Мы поощряем использование LLM в разработке

Вы можете использовать абсолютно любые инструменты для выполнения задания, в том числе и LLM.



Желаем вам успехов в выполнении тестового задания ❤️

напиши agents.md для этого проекта
в конце каждого ответа обязательно должно быть описание коммита по conventional commits

пример agents.md другого проекта:
# AGENTS.md

## Project purpose

This repository contains `ru-normalizr`, a Russian text normalization library for TTS and NLP.

Core goals:
- preserve correctness of Russian numeral and grammar normalization
- prefer generalizable fixes over narrow hardcoded replacements
- avoid regressions in already working normalization cases
- keep packaging, CLI, tests, and release metadata consistent

## How to work in this repo

Before making changes, first inspect:
- `README.md`
- `CHANGELOG.md`
- `VERSIONING.md`
- relevant files in `tests/`

When changing behavior, understand which stage is responsible before editing code:
- years / dates / time
- numerals
- abbreviations / initials
- latinization
- preprocess / cleanup
- pipeline ordering

Do not make broad edits across unrelated stages unless clearly necessary.

## Change philosophy

Prefer the smallest correct fix.

Prefer:
- rule improvements that generalize
- morphology-aware or context-aware fixes
- adding or tightening tests before or together with the fix
- preserving existing public behavior unless the task explicitly requires a change

Avoid:
- one-off replacements for a single phrase if the real issue is in a reusable rule
- silent behavior changes without tests
- changing defaults casually
- unnecessary refactors during bugfix tasks
- adding dependencies unless explicitly justified

If a bug can be reproduced, add or update a test that fails before the fix whenever practical.

Do not add special-case replacements for a single token, phrase, or sentence unless the repository already intentionally handles that class of exceptions and the general rule approach is demonstrably worse.

Before changing normalization behavior, inspect existing tests for that feature area to understand the current intended behavior.

Preferred bugfix workflow:
1. reproduce the issue
2. locate the responsible normalization stage
3. add or update a failing test when practical
4. implement the smallest correct fix
5. run targeted checks
6. run broader validation if the change has wider impact
7. update docs/changelog if needed

## Tests and validation

For behavior changes, add or update tests in `tests/`.

Run the relevant checks before finishing.
Preferred full validation flow:

```bash
py -3.12 scripts/dev.py check
```

If only a quick targeted pass is needed during iteration, you may use:

```bash
py -3.12 scripts/dev.py test
py -3.12 scripts/dev.py lint
```

If tests are already failing before your change, do not claim the repository is fully green. Report which failures were pre-existing and which are caused or fixed by your changes.
If something could not be run, say so explicitly.

## Changelog and release discipline

Follow `VERSIONING.md` and `PYPI_RELEASE_CHECKLIST.md`.

### Update `CHANGELOG.md`

Update `CHANGELOG.md` for any user-visible change, including:

* normalization behavior changes
* bug fixes affecting output
* CLI changes
* packaging / release / CI changes relevant to users or contributors
* meaningful documentation updates

Put unreleased work under `## Unreleased` unless the task is explicitly a release task.

### Version bumps

Do not bump the version unless the task is explicitly about making a release or preparing a release.

When performing a release:

* update version in `__init__.py`
* update version in `pyproject.toml`
* add the release entry in `CHANGELOG.md`
* keep versions synchronized

Any intentional normalization output change must be covered by tests and mentioned in `CHANGELOG.md`.

## Instruction priority

If instructions conflict, follow this order:
1. explicit user task
2. repository safety and correctness
3. this AGENTS.md
4. local optimization or refactoring preferences

Do not change public function signatures, option names, CLI flags, or default behaviors unless the task explicitly requires it.

## Documentation rules

If public behavior changes, update examples and docs that would become outdated, especially:

* `README.md`
* CLI usage examples
* option descriptions
* release notes / changelog

Do not rewrite large parts of the README unless needed for the task.

## Code style

Keep the existing project style.

* keep edits focused
* avoid unnecessary renames
* avoid unrelated formatting churn
* preserve import and module organization unless there is a clear reason to change it

## Packaging and repository hygiene

Do not commit generated artifacts or caches.
Do not commit build outputs, egg-info folders, or temporary files.
Do not add files to distributions unless they are intentionally part of the package.

## When uncertain

If multiple fixes are possible, prefer the one that:

1. preserves current expected behavior
2. is covered by tests
3. is more general and less ad hoc
4. keeps the public API and CLI stable

## Final task output

When finishing a task

1. run
```bash
py -3.12 scripts/dev.py check
````

2. Update CHANGELOG.md
Do not update `CHANGELOG.md` for purely internal refactors or test-only changes unless they affect contributors in a meaningful way.

3. provide:
* what changed
* which files were modified
* which checks/tests were run
* any remaining risks or edge cases
* TL;DR in Russian
* conventional commits commit name
=============================================================================================================================================
Готово: написал [AGENTS.md](c:/1projects/test-task-for-junior-backend-developer/AGENTS.md) под этот Go-проект и тестовое задание.

Что добавлено:
- назначение проекта и структура репозитория;
- правила работы по слоям `domain/usecase/repository/http`;
- рекомендации по проектированию периодичности задач;
- требования к миграциям, OpenAPI и README;
- проверки `go test ./...`, `go vet ./...`, Docker Compose;
- напоминание про обязательный `HISTORY.md`;
- правило для финального ответа с Conventional Commits.

Проверки: прочитал итоговый `AGENTS.md` и проверил `git status --short`. Тесты не запускал, потому что изменялась только документация.

TL;DR: `AGENTS.md` заполнен инструкциями для разработки фичи периодических задач в этом проекте.

Commit: docs(agents): add project workflow instructions
=============================================================================================================================================
Придумай план, как реализовать эту задачу
=============================================================================================================================================
Я бы реализовал фичу как генерацию конкретных задач-экземпляров из шаблона периодичности при создании задачи. Это проще проверить, понятно для API и не требует фонового планировщика.

**Ключевое решение**

Добавить к задаче дату выполнения, например `due_date`, и при создании периодической задачи создавать несколько обычных задач на рассчитанные даты.

Для ограничения генерации ввести обязательный диапазон:

```json
"recurrence": {
  "type": "daily",
  "start_date": "2026-05-01",
  "end_date": "2026-05-31",
  "interval": 2
}
```

Без `recurrence` API работает как раньше и создает одну задачу.

**План реализации**

1. **Спроектировать контракт API**
   - Добавить в `POST /api/v1/tasks` необязательное поле `recurrence`.
   - Добавить `due_date` в задачу.
   - Для периодической задачи вернуть список созданных задач или объект с `items`.
   - Описать форматы:
     - `daily`: `interval`
     - `monthly`: `day`
     - `specific_dates`: `dates`
     - `month_day_parity`: `parity: even | odd`

2. **Обновить доменную модель**
   - В `internal/domain/task/task.go` добавить:
     - `DueDate`
     - `RecurrenceType`
     - структуры/константы для recurrence.
   - Держать бизнес-термины в domain/usecase, а не в handler.

3. **Обновить usecase**
   - Расширить `CreateInput`.
   - Добавить валидацию recurrence:
     - `start_date <= end_date`
     - диапазон не слишком большой, например максимум 1 год
     - `interval > 0`
     - monthly day от 1 до 30
     - specific dates уникальны и лежат в диапазоне
   - Добавить функцию генерации дат:
     - `daily`: каждые `n` дней от `start_date`
     - `monthly`: только месяцы, где нужное число существует
     - `specific_dates`: только указанные даты
     - `even/odd`: по числу месяца
   - Для обычной задачи создавать одну запись.

4. **Обновить repository**
   - Добавить поддержку `due_date`.
   - Добавить метод массового создания, например `CreateMany`.
   - Для периодической задачи использовать транзакцию.
   - Вернуть все созданные задачи после insert.

5. **Обновить БД**
   - В `migrations/0001_create_tasks.up.sql` добавить:
     - `due_date DATE`
     - возможно `recurrence_group_id UUID` или `parent_task_id`, чтобы связывать экземпляры одной серии.
   - Добавить индекс по `due_date`, если список задач будет сортироваться/фильтроваться по дате.

6. **Обновить HTTP слой**
   - Расширить DTO в `internal/transport/http/handlers/dto.go`.
   - В handler передавать recurrence в usecase.
   - Сохранить `DisallowUnknownFields`.
   - Аккуратно решить ответ `POST`:
     - для одной задачи можно вернуть прежний объект;
     - для recurrence лучше вернуть `{ "items": [...] }`, но это меняет контракт.
   - Я бы выбрал единый ответ `{ "items": [...] }` только если готов документировать breaking change. Иначе лучше добавить отдельный endpoint, например `POST /api/v1/tasks/batch`, но для тестового проще оставить `POST /tasks` и явно описать новый ответ.

7. **Обновить OpenAPI**
   - Добавить схемы recurrence.
   - Добавить `due_date`.
   - Добавить примеры запросов для всех типов периодичности.
   - Описать ошибки `400`.

8. **Добавить тесты**
   - Минимум тесты usecase/date generation:
     - daily every 2 days
     - monthly day 30 через февраль
     - specific dates с дублями
     - even/odd days
     - invalid ranges
   - Отдельно проверить, что без recurrence создается одна задача как раньше.

9. **Обновить README**
   - Описать принятые допущения.
   - Добавить примеры API.
   - Объяснить, что задачи генерируются сразу на заданный диапазон.
   - Указать, что после изменения схемы нужно `docker compose down -v`.

10. **Добавить HISTORY.md**
   - Так как это обязательное условие задания.
   - Зафиксировать историю взаимодействия с LLM в разумном формате.

**Самое важное допущение для README**

Периодическая задача не является “живым расписанием”, которое само создает задачи в будущем. API сразу генерирует задачи-экземпляры на выбранный пользователем диапазон дат. Это осознанное упрощение: оно закрывает потребность клиента без фоновых воркеров, cron и сложной логики поддержки серий.

Commit: docs(plan): outline recurring tasks implementation approach
=============================================================================================================================================
Типы задач по периодичности:

- ежедневные (каждый n-й день),
- ежемесячные - задачи на каждое определенное число месяца (от 1 до 30),
- на конкретные даты — задачи создаются только на указанные даты,
- четные/нечетные дни месяца - задачи создаются либо только на четные числа, либо только на нечетные.

Мне кажется предложенный интерфейс плохим по UX/UI.

Я провёл рисёрч по Google tasks и другим и думаю, что лучше сделать

Повторять каждые:
N (и вверх и вниз стрелочки для + и -)
дней/недель/месяцев/лет

во сколько

начиная с какого времени

и когда заканчивать(никогда, в такую то дату, или после стольких то повторений)

Мне кажется что лучше так.
Также нужно добавить хорошие defaults для быстрого добавления задачи
и внизу несколько кнопок со стандартными значениями. Например ежедневно, ежемесячно, чётные нечетные дни. хотя вот с задачей чётные нечётные дни не знаю какой лучший ux/ui

=============================================================================================================================================
Согласен: для пользователя интерфейс “тип: daily/monthly/specific/even” выглядит технически, а не продуктово. Лучше сделать UX как в календарях: **“Повторять каждые N дней/недель/месяцев/лет” + старт + время + окончание**, а требования задания закрыть через пресеты и расширенные настройки.

Я бы разделил это так:

**UX-слой**

Основная форма:

```text
Дата и время выполнения: [28.04.2026] [09:00]

Повтор:
[Не повторять v]

Если повтор включён:

Повторять каждые:
[-] [1] [+] [день / неделя / месяц / год]

Начинать:
[28.04.2026] [09:00]

Заканчивать:
(o) Никогда
( ) В дату: [дата]
( ) После: [-] [10] [+] повторений
```

Быстрые кнопки снизу:

```text
[Сегодня] [Завтра] [Ежедневно] [Еженедельно] [Ежемесячно] [Чётные дни] [Нечётные дни]
```

Для “чётные/нечётные” я бы не делал это главным вариантом в первом уровне UI. Лучше как пресеты или как блок в расширенных настройках:

```text
Дополнительно для месяца:
Дни месяца:
(o) Каждый день по правилу
( ) Только чётные числа
( ) Только нечётные числа
( ) Конкретные даты
```

Так пользователь не видит редкий сценарий сразу, но он доступен.

**Как это отразить в backend**

В backend не обязательно копировать UI 1-в-1. Я бы сделал модель ближе к recurrence rule:

```json
{
  "title": "Обзвон пациентов",
  "description": "Проверить состояние после операции",
  "due_at": "2026-04-28T09:00:00+03:00",
  "recurrence": {
    "frequency": "day",
    "interval": 1,
    "ends": {
      "mode": "after_count",
      "count": 10
    }
  }
}
```

Для ежемесячного числа:

```json
{
  "recurrence": {
    "frequency": "month",
    "interval": 1,
    "month_day": 15,
    "ends": {
      "mode": "on_date",
      "date": "2026-12-31"
    }
  }
}
```

Для конкретных дат:

```json
{
  "recurrence": {
    "frequency": "specific_dates",
    "dates": [
      "2026-05-01T09:00:00+03:00",
      "2026-05-10T09:00:00+03:00"
    ]
  }
}
```

Для чётных/нечётных:

```json
{
  "recurrence": {
    "frequency": "month_day_parity",
    "parity": "even",
    "time": "09:00",
    "starts_on": "2026-05-01",
    "ends": {
      "mode": "on_date",
      "date": "2026-05-31"
    }
  }
}
```

**Важное ограничение**

Для тестового я бы не добавлял годы и недели в первую реализацию, если они не нужны по заданию. В UI можно заложить такую идею, но backend лучше реализовать строго то, что требуется:

- каждые N дней;
- каждый месяц в число 1-30;
- конкретные даты;
- чётные/нечётные дни месяца;
- окончание по дате или после N повторений.

`никогда` можно поддержать только если есть фоновой генератор будущих задач. Если мы генерируем задачи сразу при создании, то “никогда” опасно: получится бесконечная генерация. Поэтому для первой версии лучше либо запретить `never`, либо трактовать его как “создать на ближайшие 30/90/365 дней” и явно написать это в README.

**Хорошие defaults**

Я бы сделал такие:

- если задача без повтора: `due_at = now + 1 hour` или пользовательская дата, если передана;
- если включили повтор: `interval = 1`;
- `frequency = day`;
- время брать из `due_at`;
- окончание по умолчанию: `after_count = 10` или `until = start + 30 days`;
- статус всех созданных задач: `new`;
- часовой пояс: брать из `due_at`, хранить в UTC, дату показывать в пользовательском timezone.

**Итоговая продуктовая идея**

UI должен быть человекоцентричным: “когда и как часто повторять”. Backend должен быть строгим: валидируемое recurrence-правило, ограниченная генерация, понятные ошибки и предсказуемые даты.

Commit: docs(plan): refine recurrence ux and api design
=============================================================================================================================================
Я думаю лучше следовать духу задания, а не его букве. Сделай годы и недели, это может пригодиться при реальном использовании.

По архитектуре мне всё нравится, приступай к выполнению.
Пиши git commit самостоятельно, а не просто название коммита. Закоммить всё атомарно согласно Atomic Commits по conventional commits. Перед коммитом проверяй тесты+линтер

=============================================================================================================================================

Готово. Реализация продолжена и всё закоммичено реальными atomic commits.

Что сделано:
- добавлена генерация периодических задач-экземпляров;
- поддержаны `day`, `week`, `month`, `year`, `specific_dates`, `month_day_parity`;
- добавлены `due_at` и `recurrence_series_id`;
- recurring insert выполняется транзакционно через `CreateMany`;
- `PUT /tasks/{id}` обновляет только конкретную задачу и не принимает `recurrence`;
- добавлены unit-тесты для генерации дат;
- `README.md`, OpenAPI и `HISTORY.md` приведены в порядок.

Коммиты:
```text
55a6b1d docs(agents): add project workflow instructions
f013f64 feat(tasks): implement recurring task creation
72165c1 test(tasks): cover recurrence date generation
4701666 fix(tasks): restrict recurrence payload to creation
3c9dc24 docs(history): format llm conversation log
3727f9c docs(tasks): document recurrence api and assumptions
```

Проверки:
```text
go test ./...
go vet ./...
```

Обе проверки проходят. `git status --short` чистый.

Docker Compose не запускал, потому что финальная проверка была на уровне Go-тестов и vet; для ручной проверки БД после изменения миграции нужно пересоздать volume через `docker compose down -v`.

TL;DR: фича периодических задач реализована, история LLM оформлена нормально, документация обновлена, всё закоммичено атомарно.

Commit: docs(tasks): document recurrence api and assumptions

=============================================================================================================================================

Ок, я проверил код, в целом норм.
docker compose up поднимается.
но без фильтрации по датам пользоваться периодическими задачами неудобно. Если серия создает много задач, GET /tasks выдает слишком много задач, это неудобно. Добавь due_from и due_to, чтобы получать задачи на день/неделю/месяц
Но в рамках тестового наверное не буду это выполнять, остановимся тут