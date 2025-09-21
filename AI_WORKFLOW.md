<h2 id="toc">Оглавление</h2>
<ul>
  <li><a href="#task-1">Задача 1: Тестирование приложения</a></li>
  <li><a href="#task-2">Задача 2: Документация</a></li>
  <li><a href="#task-3">Задача 3: Незнакомый язык</a></li>
</ul>

<h1 id="task-1">Задача 1: Тестирование приложения</h1>
<p>Для тестирования использовал <strong>CODEX</strong>, модель <strong>gpt-5-codex (medium)</strong> в режиме <em>Agent (full access)</em>.</p>
<hr />
<h2>Промпт</h2>
<pre><code>Внутри app/ (добавил через submodule) находится стороннее приложение, которое еще в разработке, но для него уже готовы какие-то микросервисы и определена базовая архитектура.

Твоя задача сейчас подробно изучить этот проект и полностью покрыть его тестами. Все новые файлы создавай в /task1-testing, другие части репозитория не изменяй.
Обязательно покрой проект:
- **Unit тесты** основных функций.  
- **Интеграционные тесты** API.  
- **Edge cases** и **error handling**.  
- **Performance тесты** (если применимо).

Проект должен быть покрыт максимально близко к 100%, все тесты должны проходить успешно. Набор тестов должен быть обширным, покрывать каждый сервсис и весь проект в целом.

В конце, когда тесты будут готовы еще раз запусти их, убедись в их верности выполнения, убедись что все тесты находятся в /task1-testing. Добавь небольшую инструкцию по запуску тестов и к ней небольшую документацию какой тест за что отвечает.
</code></pre>
<hr />
<h2>Результаты работы CODEX</h2>
<p>В задачах на покрытие тестами разных приложений <strong>CODEX</strong> справляется отлично сам.</p>
<ul>
  <li>Во-первых, это очень мощный агент, который сам умеет декомпозировать задачи на более простые.</li>
  <li>В моем случае он разбил такой промпт на <strong>5 разных подзадач</strong> и выполнял их по порядку.</li>
  <li>В том числе чем хорош CODEX — он <strong>сам прогоняет эти тесты и итерируется</strong>, пока не будут достигнуты критерии приемки.</li>
</ul>
<p>Всего на все задачи ушло около <strong>15 минут</strong>.</p>
<hr />
<h2>Итог</h2>
<ul>
  <li>Агент справился <strong>с первого раза</strong> отлично, на первый взгляд все тесты необходимы и написаны грамотно.</li>
  <li>В директории <a href="task1-testing">task1-testing</a> находится файл <a href="task1-testing/README.md">README.md</a> с инструкциями и документацией к тестам.</li>
</ul>
<h3>Артефакты</h3>
<ul>
  <li><a href="task1-testing">task1-testing</a> — директория с тестовым покрытием проекта.</li>
  <li><a href="task1-testing/README.md">task1-testing/README.md</a> — инструкция по запуску тестов и описание их назначения.</li>
</ul>
<h3>Нюансы</h3>
<ul>
  <li>Отсутствие докстрингов к функциям тестирования.</li>
  <li>Комментарии и документация на английском языке (хотя явно об этом не просил).
    <ul>
      <li>Промпт написан на русском, но, вероятно, для оптимизации агент <strong>декомпозирует на английском</strong>.</li>
      <li>Поэтому в ответе модели и в коде встречаются английские комментарии.</li>
    </ul>
  </li>
  <li>Иногда несоблюдается линтер (<strong>PEP8</strong>, длина строки ≤ 79 символов).
    <ul>
      <li>Это можно подправить дополнительной инструкцией к первому промпту.</li>
      <li>Или — что предпочтительнее — новой итерацией и отдельным промптом (так как изменения требуются лишь косметические).</li>
    </ul>
  </li>
</ul>
<hr />
<h2>Рекомендации по улучшению</h2>
<p>Для улучшения результатов можно:</p>
<ul>
  <li>Потратить дополнительное время на улучшение промпта:
    <ul>
      <li>добавить более подробные инструкции и критерии приемки,</li>
      <li>указать необходимые тесты,</li>
      <li>добавить другую важную информацию.</li>
    </ul>
  </li>
  <li>Перевести промпт на английский язык.</li>
  <li>Добавить разметку в промпт для модели.</li>
</ul>

<h1 id="task-2">Задача 2: Документация</h1>
<p>Для написания документации использовал <strong>CODEX</strong>, модель <strong>gpt-5-codex (high)</strong> в режиме <em>Agent</em>.</p>
<hr />
<h2>Промпт</h2>
<pre><code>Внутри app/ (добавил через submodule) находится стороннее приложение, которое еще в разработке, но для него уже готовы какие-то микросервисы и определена базовая архитектура.

Твоя задача сейчас подробно изучить этот проект и расписать подробную документацию по нему. Все новые файлы создавай в /task2-documentation, другие части репозитория не изменяй.

Обязательно в документации укажи:
- **README** с установкой и запуском.  
- **API документация** (если есть API).  
- **Примеры использования**.  
- **Troubleshooting** секция.

Остальное указывай по необходимости.
Документация должна быть максимально подробная, с указанием всех нюансов работы каждого сервиса и всего проекта в целом. Стек технологий, архитектура, контракты и все остальное должно явно отражаться в документации.

Когда завершишь документацию - прочитай все что ты написал, сравни с действистельностью, работу отдавай только когда будешь уверен что документация на 100% описывает и соответстует коду проекта.
</code></pre>
<hr />
<h2>Результаты работы CODEX</h2>
<p>Агент отлично справился с задачей — вся документация соответствует проекту.</p>
<p>Однако:</p>
<ul>
  <li>Не хватало <strong>визуальных диаграмм</strong>.</li>
  <li>Не хватало <strong>API-документации</strong> в общепринятом формате.</li>
</ul>
<hr />
<h2>Второй промпт</h2>
<pre><code>Сделай диаграммы на основе новой документации для удобного онбординга. Также добавь документацию к API по стандарту swagger
</code></pre>
<hr />
<h2>Итог</h2>
<ul>
  <li>Агент дополнил <a href="task2-documentation/ARCHITECTURE.md">task2-documentation/ARCHITECTURE.md</a> разделом <strong>Visual Overview</strong> с описанными диаграммами.</li>
  <li>Был добавлен файл <a href="task2-documentation/openapi.yaml">task2-documentation/openapi.yaml</a> с описанием API.</li>
  <li>Теперь документация стала более информативной и удобной для изучения и онбординга новых разработчиков.</li>
</ul>
<h3>Артефакты</h3>
<ul>
  <li><a href="task2-documentation/README.md">task2-documentation/README.md</a> — сценарии развёртывания и базовое описание сервиса.</li>
  <li><a href="task2-documentation/API_REFERENCE.md">task2-documentation/API_REFERENCE.md</a> — структурированная справка по эндпоинтам.</li>
  <li><a href="task2-documentation/ARCHITECTURE.md">task2-documentation/ARCHITECTURE.md</a> — архитектурное обоснование и визуальные диаграммы.</li>
  <li><a href="task2-documentation/openapi.yaml">task2-documentation/openapi.yaml</a> — спецификация Swagger для генераторов и проверки контрактов.</li>
</ul>
<hr />
<h2>Выводы</h2>
<p>Результат работы меня удовлетворяет.</p>
<h3>Что можно улучшить</h3>
<ul>
  <li>Перевести документацию на <strong>русский язык</strong> (отдельным промптом или вручную).</li>
  <li>В изначальном промпте сразу указать:
    <ul>
      <li>какие диаграммы мы хотим получить,</li>
      <li>в каком формате нужна API-документация.</li>
    </ul>
  </li>
  <li>Предварительно в режиме <code>Chat or Plan</code> проработать <strong>структуру документации</strong>, а только затем приступить к реализации.</li>
</ul>

<h1 id="task-3">Задача 3: Незнакомый язык</h1>
<p>При разработке любого приложения, если следовать хорошим практикам, стоит начинать всегда с документации. Сначала описываем стек, контракты, архитектуру, а уже потом, как будто собираешь мебель из Икеи, по инструкции, очень легко получается реализовать любой сложности проект.</p>
<p>Так и для вайбкодинга на любом языке, нам необходимо сначала разработать документацию. Для этого я использую ChatGPT (gpt-5 модель), так как он имеет возможность смотреть контекст из других чатов и уже обучен мною заранее на выполнение подобных задач. Вот <a href="https://chatgpt.com/share/68cfa21f-e6a4-8004-aa7e-1060575edf05">ссылка на чат</a>, в котором я разработал документацию. Немного доработав ее вручную (убрал лишние этапы, уменьшил строгость), я получил два файла <a href="task3-unknown-language/ARCHITECTURE.md">ARCHITECTURE.md</a> и <a href="task3-unknown-language/SPEC.md">SPEC.md</a> — их достаточно, чтобы разработать необходимое приложение.</p>
<p>Затем переходим в CODEX, модель gpt-5-codex (medium) в режиме Agent (full access).</p>
<h2>Промпт</h2>
<pre><code>Задача - разработать небольшой проект, но полностью функциональный по описанию.

В ARCHITECTURE.md описаны архитектурные особенности, стек технологий и базовые принципы разработки.
В SPEC.md уже описано техзадание более подробно.

Твоя цель, следуя этим инструкциям, разработать приложение на языке GO.

Приложение должно полностью следовать принципам Clean Architecture: независимый домен, ясные границы, направленная зависимость внутрь, тестируемость без инфраструктуры, лёгкая смена UI/БД/фреймворков.
В конце я хочу видеть:
- Готовое рабочее приложение.
- Тесты под каждый модуль.
- Документацию в файле README.MD, максимально подробно о проекте, как его развернуть и как пользоватсья.
- Чистый, гибкий и задокументированный код.

Если в процессе возникнут сложности с сетью или доступами - я готов помочь решить.

Когда закончишь разработку, убедись, что все требования выше соблюдены, только тогда сдавай проект (Прогони тесты, прогони линтеры, убедись что документация полная и соответствует действительности).
</code></pre>
<p>Я так же явно указал для контекста файлы с документацией и тогда началась разработка. Заняло это около 20 минут, на выходе получился уже готовый проект, но не до конца рабочий. Ошибка моя была в том, что я заранее не установил никакие GO зависимости в рабочую среду, а агент по какой-то причине это проигнорировал, поэтому он не смог сам прогнать тесты и линтер.</p>
<p>Я установил зависимости и в этом же чате продолжил промптом:</p>
<pre><code>Я установил нужные зависимости, теперь прогони линтер, исправь недочеты и убедись, что проект запускается и работает
</code></pre>
<p>Агент пробежался линтером, исправил кучу недостатков в коде — добавил комментарии к функциям. Я самостоятельно прогнал линты и тесты (в <a href="task3-unknown-language/README.md">README.md</a> агент оставил пошаговую инструкцию) и все заработало.</p>
<p>Теперь необходимо убедиться, а работает ли вообще наше приложение, для этого я решил воспользоваться коллекцией в Postman, заодно сгенерировав документацию к API в открытом формате. Тогда сначала агент разработает документацию и только затем по ней будет писать коллекцию, во избежании лишних артефактов и галлюцинаций.</p>
<h2>Промпт</h2>
<pre><code>Сгенерируй документацию к API по стандарту swagger. Должно быть максимально подробно, со всеми вариантами схем, возвращаемых значений и ошибок.

Затем создай обширный тестовый прогон этой API через postman - создай конфиг, а я его импортирую и протестирую функционал.
</code></pre>
<p>Как итог я получил файлы <a href="task3-unknown-language/api/openapi.yaml">openapi.yaml</a> и <a href="task3-unknown-language/api/postman_collection.json">postman_collection.json</a>. Импортировав коллекцию и запустив, я увидел, что что-то идет не так, потому что постоянно летят 500 ответы на запросы.</p>
<p>В новом чате я пишу агенту</p>
<details>
  <summary>Логи первого прогона Postman</summary>
  <pre><code>При прогоне тестов в postman на всех запросах к базе данных увидел ERR unexpected error error="begin tx: sql: database is closed", и все запросы вернули 500

Sep 21 13:04:35.423 INF http server starting addr=0.0.0.0:8089
Sep 21 13:04:57.809 INF request completed method=GET path=/healthz request_id=3916041e-71d2-4372-89be-ac1ad112a1c0 status=200 duration=42.064µs
Sep 21 13:04:57.889 INF request completed method=GET path=/readyz request_id=a4f1978f-a1a1-4fc8-8a58-fe778d9394da status=503 duration=22.596µs
Sep 21 13:04:58.678 INF request completed method=GET path=/metrics request_id=01e33f03-9120-4ed2-9f9b-7206a9083190 status=200 duration=159.184µs
Sep 21 13:04:59.615 ERR unexpected error error="begin tx: sql: database is closed"
Sep 21 13:04:59.615 INF request completed method=POST path=/v1/providers request_id=6baae339-5cd0-4ae7-86a0-9b8f99e1710e status=500 duration=108.262µs
Sep 21 13:04:59.702 ERR unexpected error error="list providers: sql: database is closed"
Sep 21 13:04:59.702 INF request completed method=GET path=/v1/providers request_id=0f558296-55d0-4498-8fa9-0f8021b40e58 status=500 duration=50.276µs
Sep 21 13:04:59.775 ERR unexpected error error="get provider: sql: database is closed"
Sep 21 13:04:59.775 INF request completed method=GET path=/v1/providers/{{providerId}} request_id=99d96620-8b79-4527-9b0f-4bd36f993c98 status=500 duration=45.344µs
Sep 21 13:04:59.864 ERR unexpected error error="begin tx: sql: database is closed"
Sep 21 13:04:59.864 INF request completed method=POST path=/v1/credentials request_id=a5d9769b-b2cd-430e-901c-fd4f1545f4a8 status=500 duration=91.089µs
Sep 21 13:04:59.954 ERR unexpected error error="list credentials: sql: database is closed"
Sep 21 13:04:59.954 INF request completed method=GET path=/v1/credentials request_id=d37d1bd9-f78c-4feb-8658-59ba079468b6 status=500 duration=45.28µs
Sep 21 13:05:00.043 ERR unexpected error error="get credential: sql: database is closed"
Sep 21 13:05:00.043 INF request completed method=GET path=/v1/credentials/00000000-0000-0000-0000-000000000000 request_id=c3ebef21-d24b-4359-8c1a-650dac831109 статус=500 duration=45.016µs
Sep 21 13:05:00.134 ERR unexpected error error="begin tx: sql: database is closed"
Sep 21 13:05:00.134 INF request completed method=PUT path=/v1/credentials/00000000-0000-0000-0000-000000000000 request_id=b957dc23-d498-47c6-a93f-5fcf49befb0f status=500 duration=83.745µs
Sep 21 13:05:00.223 ERR unexpected error error="begin tx: sql: database is closed"
Sep 21 13:05:00.223 INF request completed method=POST path=/v1/credentials/00000000-0000-0000-0000-000000000000:rotate request_id=fddd42af-9a1c-4b3a-a99e-22ca130fe6c8 status=500 duration=128.197µs
Sep 21 13:05:00.313 ERR unexpected error error="begin tx: sql: database is closed"
Sep 21 13:05:00.313 INF request completed method=POST path=/v1/credentials/00000000-0000-0000-0000-000000000000:revoke request_id=ca5511f2-46a2-445d-8ba8-e4ed9cdd9ef9 status=500 duration=48.099µs
Sep 21 13:05:00.403 ERR unexpected error error="begin tx: sql: database is closed"
Sep 21 13:05:00.403 INF request completed method=POST path=/v1/credentials/00000000-0000-0000-0000-000000000000:reveal request_id=9c9fd3e1-ba3d-4579-8936-522f9058b0f2 status=500 duration=74.21µs
Sep 21 13:05:00.529 ERR unexpected error error="begin tx: sql: database is closed"
Sep 21 13:05:00.529 INF request completed method=POST path=/v1/app-tokens request_id=9b68b466-c655-48c6-9fa3-b8d91e6ea793 status=500 duration=39.683533ms
Sep 21 13:05:00.609 ERR unexpected error error="list app tokens: sql: database is closed"
Sep 21 13:05:00.609 INF request completed method=GET path=/v1/app-tokens request_id=55210415-42e3-4881-b661-c35e9587424c status=500 duration=47.865µs
Sep 21 13:05:00.683 ERR unexpected error error="begin tx: sql: database is closed"
Sep 21 13:05:00.683 INF request completed method=POST path=/v1/app-tokens/00000000-0000-0000-0000-000000000000:revoke request_id=a1ac7928-a0b0-49c4-898e-297e84d6219e status=500 duration=45.062µs
Sep 21 13:05:00.772 ERR unexpected error error="list audit logs: sql: database is closed"
Sep 21 13:05:00.772 INF request completed method=GET path=/v1/audit request_id=9678bb5d-554d-41c4-a6ec-9df197d8f567 status=500 duration=48.371µs

Посмотри в чем проблема, база данных существует по пути, указанному в .env
</code></pre>
</details>
<p>Он нашел ошибку - соединение с базой не закрывалось после применения миграций, исправил это в коде и я еще раз прогоняю коллекцию. По итогу лишь один запрос выдал ошибку в логах, я все так же пишу агенту</p>
<details>
  <summary>Логи повторного прогона</summary>
  <pre><code>Sep 21 13:49:46.217 ERR unexpected error error="fetch credential version: sql: no rows in result set"
Sep 21 13:49:46.217 INF request completed method=POST path=/v1/credentials/00000000-0000-0000-0000-000000000000:rotate request_id=b1720e08-8a8b-4b18-b2ea-bb0e48bcb5e4 status=500 duration=205.087µs

еще один тест завершился ошибкой
</code></pre>
</details>
<p>Тогда он добавил еще один обработчик исключений для этого случая, и уже на третий прогон тесты postman проходят успешно.</p>
<h2>Итог</h2>
<ul>
  <li>Мы имеем готовое приложение с тестовым покрытием и подробной документацией.</li>
  <li>Код остался читаемым после автогенерации: проблемы с подключением к базе и повторным тестированием решены.</li>
  <li>Подход «сначала план, потом реализация через агента» снова подтвердил эффективность, даже при работе с незнакомым стеком.</li>
</ul>
<h3>Артефакты</h3>
<ul>
  <li><a href="task3-unknown-language/README.md">task3-unknown-language/README.md</a> — руководство по запуску и отладке.</li>
  <li><a href="task3-unknown-language/ARCHITECTURE.md">task3-unknown-language/ARCHITECTURE.md</a> — архитектурные решения и диаграммы.</li>
  <li><a href="task3-unknown-language/SPEC.md">task3-unknown-language/SPEC.md</a> — полное техническое задание.</li>
  <li><a href="task3-unknown-language/api/openapi.yaml">task3-unknown-language/api/openapi.yaml</a> — спецификация API для валидации контрактов.</li>
  <li><a href="task3-unknown-language/api/postman_collection.json">task3-unknown-language/api/postman_collection.json</a> — коллекция Postman для регрессионного тестирования.</li>
</ul>
