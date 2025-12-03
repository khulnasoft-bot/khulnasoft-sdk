# Pet

Params Types:

- <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetParam">PetParam</a>

Response Types:

- <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#Pet">Pet</a>
- <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetUploadImageResponse">PetUploadImageResponse</a>

Methods:

- <code title="post /pet">client.Pet.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetService.New">New</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, body <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetNewParams">PetNewParams</a>) (<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#Pet">Pet</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /pet/{petId}">client.Pet.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetService.Get">Get</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, petID <a href="https://pkg.go.dev/builtin#int64">int64</a>) (<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#Pet">Pet</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="put /pet">client.Pet.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetService.Update">Update</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, body <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetUpdateParams">PetUpdateParams</a>) (<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#Pet">Pet</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="delete /pet/{petId}">client.Pet.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetService.Delete">Delete</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, petID <a href="https://pkg.go.dev/builtin#int64">int64</a>) <a href="https://pkg.go.dev/builtin#error">error</a></code>
- <code title="get /pet/findByStatus">client.Pet.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetService.FindByStatus">FindByStatus</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, query <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetFindByStatusParams">PetFindByStatusParams</a>) ([]<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#Pet">Pet</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /pet/findByTags">client.Pet.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetService.FindByTags">FindByTags</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, query <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetFindByTagsParams">PetFindByTagsParams</a>) ([]<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#Pet">Pet</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="post /pet/{petId}">client.Pet.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetService.UpdateWithForm">UpdateWithForm</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, petID <a href="https://pkg.go.dev/builtin#int64">int64</a>, body <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetUpdateWithFormParams">PetUpdateWithFormParams</a>) <a href="https://pkg.go.dev/builtin#error">error</a></code>
- <code title="post /pet/{petId}/uploadImage">client.Pet.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetService.UploadImage">UploadImage</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, petID <a href="https://pkg.go.dev/builtin#int64">int64</a>, body <a href="https://pkg.go.dev/builtin#io.Reader">io.Reader</a>, body <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetUploadImageParams">PetUploadImageParams</a>) (<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#PetUploadImageResponse">PetUploadImageResponse</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>

# Store

Response Types:

- <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#StoreListInventoryResponse">StoreListInventoryResponse</a>

Methods:

- <code title="get /store/inventory">client.Store.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#StoreService.ListInventory">ListInventory</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>) (<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#StoreListInventoryResponse">StoreListInventoryResponse</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>

## Order

Params Types:

- <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#OrderParam">OrderParam</a>

Response Types:

- <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#Order">Order</a>

Methods:

- <code title="post /store/order">client.Store.Order.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#StoreOrderService.New">New</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, body <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#StoreOrderNewParams">StoreOrderNewParams</a>) (<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#Order">Order</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /store/order/{orderId}">client.Store.Order.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#StoreOrderService.Get">Get</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, orderID <a href="https://pkg.go.dev/builtin#int64">int64</a>) (<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#Order">Order</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="delete /store/order/{orderId}">client.Store.Order.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#StoreOrderService.Delete">Delete</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, orderID <a href="https://pkg.go.dev/builtin#int64">int64</a>) <a href="https://pkg.go.dev/builtin#error">error</a></code>

# User

Params Types:

- <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#UserParam">UserParam</a>

Response Types:

- <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#User">User</a>

Methods:

- <code title="post /user">client.User.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#UserService.New">New</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, body <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#UserNewParams">UserNewParams</a>) (<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#User">User</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /user/{username}">client.User.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#UserService.Get">Get</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, username <a href="https://pkg.go.dev/builtin#string">string</a>) (<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#User">User</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="put /user/{username}">client.User.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#UserService.Update">Update</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, existingUsername <a href="https://pkg.go.dev/builtin#string">string</a>, body <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#UserUpdateParams">UserUpdateParams</a>) <a href="https://pkg.go.dev/builtin#error">error</a></code>
- <code title="delete /user/{username}">client.User.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#UserService.Delete">Delete</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, username <a href="https://pkg.go.dev/builtin#string">string</a>) <a href="https://pkg.go.dev/builtin#error">error</a></code>
- <code title="post /user/createWithList">client.User.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#UserService.NewWithList">NewWithList</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, body <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#UserNewWithListParams">UserNewWithListParams</a>) (<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#User">User</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /user/login">client.User.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#UserService.Login">Login</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, query <a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api">khulnasoftapi</a>.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#UserLoginParams">UserLoginParams</a>) (<a href="https://pkg.go.dev/builtin#string">string</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /user/logout">client.User.<a href="https://pkg.go.dev/github.com/khulnasoft/khulnasoft-api#UserService.Logout">Logout</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>) <a href="https://pkg.go.dev/builtin#error">error</a></code>
