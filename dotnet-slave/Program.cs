using Microsoft.Data.SqlClient;
using System.Text.Json;

var builder = WebApplication.CreateBuilder(args);
builder.Services.AddOpenApi();

var app = builder.Build();

string connectionString = "Server=.;Database=node_dotnet;Trusted_Connection=True;TrustServerCertificate=True;";

/////////////////////////////////////////////////
// INSERT (replicate)
/////////////////////////////////////////////////
app.MapPost("/replicate", async (HttpContext context) =>
{
    var data = await context.Request.ReadFromJsonAsync<InsertRequest>();

    if (data == null || data.record == null || string.IsNullOrEmpty(data.table))
    {
        Console.WriteLine(" Invalid INSERT request");
        return Results.BadRequest("Invalid insert data");
    }

    Console.WriteLine(" INSERT:");
    Console.WriteLine(JsonSerializer.Serialize(data));

    using var conn = new SqlConnection(connectionString);
    await conn.OpenAsync();

    string columns = "";
    string values = "";

    int i = 0;
    foreach (var item in data.record)
    {
        if (i > 0)
        {
            columns += ", ";
            values += ", ";
        }

        columns += item.Key;
        values += $"'{item.Value}'";
        i++;
    }

    var query = $"INSERT INTO {data.table} ({columns}) VALUES ({values})";

    Console.WriteLine("Executing:", query);

    var cmd = new SqlCommand(query, conn);
    await cmd.ExecuteNonQueryAsync();

    return Results.Ok("Inserted in .NET DB");
});

/////////////////////////////////////////////////
// CREATE TABLE (replicate)
/////////////////////////////////////////////////
app.MapPost("/replicate-create", async (HttpContext context) =>
{
    var data = await context.Request.ReadFromJsonAsync<CreateTableRequest>();

    if (data == null || string.IsNullOrEmpty(data.name) || data.columns == null || data.columns.Count == 0)
    {
        Console.WriteLine(" Invalid CREATE request");
        return Results.BadRequest("Invalid create data");
    }

    Console.WriteLine(" CREATE:");
    Console.WriteLine(JsonSerializer.Serialize(data));

    using var conn = new SqlConnection(connectionString);
    await conn.OpenAsync();

    string cols = "";
    for (int i = 0; i < data.columns.Count; i++)
    {
        if (i > 0) cols += ", ";
        cols += $"{data.columns[i]} NVARCHAR(100)";
    }

    var query = $@"
    IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = '{data.name}')
    BEGIN
        CREATE TABLE {data.name} ({cols})
    END
    ";

    Console.WriteLine("Executing:", query);

    var cmd = new SqlCommand(query, conn);
    await cmd.ExecuteNonQueryAsync();

    return Results.Ok("Table created in .NET DB");
});

/////////////////////////////////////////////////
// SELECT
/////////////////////////////////////////////////
app.MapGet("/select", async (HttpContext context) =>
{
    var table = context.Request.Query["table"].ToString();

    if (string.IsNullOrEmpty(table))
        return Results.BadRequest("Table name required");

    using var conn = new SqlConnection(connectionString);
    await conn.OpenAsync();

    var query = $"SELECT * FROM {table}";
    var cmd = new SqlCommand(query, conn);

    var reader = await cmd.ExecuteReaderAsync();

    var result = new List<Dictionary<string, object>>();

    while (await reader.ReadAsync())
    {
        var row = new Dictionary<string, object>();

        for (int i = 0; i < reader.FieldCount; i++)
        {
            row[reader.GetName(i)] = reader.GetValue(i);
        }

        result.Add(row);
    }

    return Results.Ok(result);
});

app.Run();

/////////////////////////////////////////////////
// MODELS
/////////////////////////////////////////////////
class CreateTableRequest
{
    public string name { get; set; } = "";
    public List<string> columns { get; set; } = new();
}

class InsertRequest
{
    public string table { get; set; } = "";
    public Dictionary<string, string> record { get; set; } = new();
}